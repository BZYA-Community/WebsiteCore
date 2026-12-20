package web

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

var reviewJobs struct {
	sync.Mutex
	manager *cron.Cron
	cancel  context.CancelFunc
}

// Review deadlines remain active even when optional analytics jobs are disabled.
func scheduleReviewJobs() {
	reviewJobs.Lock()
	defer reviewJobs.Unlock()
	if reviewJobs.manager != nil {
		return
	}
	interval := time.Minute
	if conf.AuditSetting != nil && conf.AuditSetting.AssignmentIntervalSeconds > 0 {
		interval = time.Duration(conf.AuditSetting.AssignmentIntervalSeconds) * time.Second
	}
	run := func() {
		if err := _ds.ReconcileReviewTasks(conf.ReviewDeadline()); err != nil {
			logrus.Errorf("review assignment reconciliation failed: %v", err)
		}
	}
	manager := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)))
	if conf.AIWorkerEnabled() {
		ctx, cancel := context.WithCancel(context.Background())
		reviewJobs.cancel = cancel
		reviewer := moderation.NewReviewer(conf.AIModerationSetting)
		audit := &auditSrv{DaoServant: base.NewDaoServant(), oss: _oss}
		workers := newAIReviewWorkers(ctx, reviewer, audit)
		workers.adoptPolicy()
		manager.Schedule(cron.Every(time.Minute), cron.FuncJob(workers.adoptPolicy))
		for range 3 {
			manager.Schedule(cron.Every(2*time.Second), cron.FuncJob(workers.run))
		}
	} else if conf.PublicationAIRequired() {
		logrus.Warn("publication moderation in queue mode: submissions will stay pending until an AI worker is configured")
		adopt := func() {
			if err := _ds.AdoptAIReviewPolicy(); err != nil {
				logrus.Error("could not transfer publications to the AI review queue")
			}
		}
		adopt()
		manager.Schedule(cron.Every(time.Minute), cron.FuncJob(adopt))
	}
	if !conf.AIModerationEnabled() {
		manager.Schedule(cron.Every(interval), cron.FuncJob(run))
		run()
	}
	manager.Schedule(cron.Every(time.Hour), cron.FuncJob(func() {
		if err := _ds.ExpireCourseUploads(_oss); err != nil {
			logrus.WithError(err).Error("course upload cleanup failed")
		}
	}))
	reviewJobs.manager = manager
	manager.Start()
}

func StopReviewJobs() {
	reviewJobs.Lock()
	manager := reviewJobs.manager
	reviewJobs.manager = nil
	cancel := reviewJobs.cancel
	reviewJobs.cancel = nil
	reviewJobs.Unlock()
	if cancel != nil {
		cancel()
	}
	if manager != nil {
		<-manager.Stop().Done()
	}
}

type reviewProvider interface {
	Review(context.Context, moderation.Input, moderation.ImageReader) (moderation.Verdict, error)
}
type aiReviewWorkers struct {
	ctx      context.Context
	reviewer reviewProvider
	audit    *auditSrv
	ready    chan struct{}
	once     sync.Once
}

func newAIReviewWorkers(ctx context.Context, reviewer reviewProvider, audit *auditSrv) *aiReviewWorkers {
	return &aiReviewWorkers{ctx: ctx, reviewer: reviewer, audit: audit, ready: make(chan struct{})}
}

func (w *aiReviewWorkers) adoptPolicy() {
	select {
	case <-w.ready:
		return
	default:
	}
	if err := w.audit.Ds.AdoptAIReviewPolicy(); err != nil {
		logrus.Error("automatic moderation could not activate its database policy")
		return
	}
	w.once.Do(func() { close(w.ready) })
}

func (w *aiReviewWorkers) run() {
	select {
	case <-w.ready:
	default:
		return
	}
	if w.ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(w.ctx, 90*time.Second)
	defer cancel()
	job, err := w.audit.Ds.ClaimAIReview(ctx, 2*time.Minute)
	if err != nil {
		logrus.Error("automatic moderation could not claim a review task")
		return
	}
	if job == nil {
		return
	}
	readImage := func(ctx context.Context, key string, limit int64) ([]byte, error) {
		reader, ok := w.audit.oss.(interface {
			ReadModerationImage(context.Context, string, int64) ([]byte, error)
		})
		if !ok {
			return nil, moderation.ErrImageFormat
		}
		return reader.ReadModerationImage(ctx, key, limit)
	}
	verdict, err := w.reviewer.Review(ctx, job.Input, readImage)
	if err != nil {
		logrus.WithFields(logrus.Fields{"task_id": job.TaskID, "attempt": job.Attempts}).Warn("automatic moderation verdict unavailable; task remains pending")
	}
	writeCtx, stop := context.WithTimeout(context.WithoutCancel(w.ctx), 10*time.Second)
	defer stop()
	decision, err := w.audit.Ds.FinishAIReview(writeCtx, job, verdict)
	if err != nil && !errors.Is(err, core.ErrReviewStale) {
		logrus.WithField("task_id", job.TaskID).Error("automatic moderation could not record a review decision")
	}
	if decision != nil && err == nil {
		w.audit.afterAIReview(decision, verdict)
	}
}

func (s *auditSrv) afterAIReview(result *core.ReviewDecision, verdict moderation.Verdict) {
	task := result.Task
	approved := verdict.Action == "approve"
	switch task.Kind {
	case ms.ReviewPost:
		post, err := s.Ds.GetPostByID(task.TargetID)
		if err != nil {
			return
		}
		if approved && post.AuditStatus == ms.PostAuditApproved {
			s.PushPostToSearch(post)
		} else if !approved && post.AuditStatus == ms.PostAuditRejected {
			if err := s.DeleteSearchPost(post); err != nil {
				logrus.WithError(err).Error("remove rejected post from search")
			}
		}
		cache.OnExpireIndexTweetEvent(post.UserID)
		s.notifyAuditResult(post, approved, verdict.Reason)
	case ms.ReviewComment, ms.ReviewReply:
		post, err := s.Ds.GetPostByID(result.ParentID)
		if err != nil {
			return
		}
		if task.Kind == ms.ReviewComment {
			comment, err := s.Ds.GetCommentByID(task.TargetID)
			if err == nil {
				if approved {
					s.notifyCommentApproved(post, comment)
				}
				onCommentActionEvent(post.ID, comment.ID, _commentActionAudit)
			}
		} else if reply, err := s.Ds.GetCommentReplyByID(task.TargetID); err == nil {
			if comment, err := s.Ds.GetCommentByID(reply.CommentID); err == nil {
				if approved {
					s.notifyReplyApproved(post, comment, reply)
				}
				onCommentActionEvent(post.ID, comment.ID, _commentActionAudit)
			}
		}
		s.syncCommentParentSearch(post)
		s.notifyCommentAuditResult(task.AuthorID, task.Kind == ms.ReviewReply, post.ID, fmt.Sprintf("#%d", task.TargetID), verdict.Reason, approved)
	case ms.ReviewCourseQuestion, ms.ReviewCourseAnswer:
		s.notifyCommentAuditResult(task.AuthorID, task.Kind == ms.ReviewCourseAnswer, 0, fmt.Sprintf("#%d", task.TargetID), verdict.Reason, approved)
	case ms.ReviewNickname, ms.ReviewAvatar, ms.ReviewAbout:
		user, err := s.Ds.GetUserByID(task.AuthorID)
		if err != nil {
			return
		}
		field := "昵称"
		if task.Kind == ms.ReviewAbout {
			field = "个人资料"
		}
		if task.Kind == ms.ReviewAvatar {
			field = "头像"
			expireAvatarCaches(user.ID, user.Username)
		} else {
			onChangeUsernameEvent(user.ID, user.Username)
		}
		brief, message := field+"审核通过", "你的"+field+"变更已通过自动审核。"
		if !approved {
			brief, message = field+"审核未通过", verdict.Reason
		}
		onCreateMessageEvent(&ms.Message{ReceiverUserID: user.ID, Type: ms.MsgTypeSystem, Brief: brief, Content: message})
	}
}
