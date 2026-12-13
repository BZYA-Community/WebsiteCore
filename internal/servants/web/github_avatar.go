package web

import (
	"context"
	"errors"
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type githubAvatarPreference struct {
	AvatarSync bool   `json:"avatar_sync"`
	Avatar     string `json:"avatar"`
}

func (s *githubOAuth) updateAvatarPreference(c *gin.Context) (any, error) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if c.ShouldBindJSON(&req) != nil || req.Enabled == nil {
		return nil, xerror.InvalidParams
	}
	return s.account.setGitHubAvatarSync(c.Request.Context(), currentSecurityUser(c), *req.Enabled)
}

func (s *accountSecurity) setGitHubAvatarSync(ctx context.Context, session *ms.User, enabled bool) (githubAvatarPreference, error) {
	var result githubAvatarPreference
	var changed bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		var row struct {
			Avatar      string
			GitHubID    int64 `gorm:"column:github_user_id"`
			SyncEnabled bool
		}
		err = tx.Table("p_user").
			Select("p_user.avatar, p_account_github.github_user_id, p_user.github_avatar_id IS NOT NULL AS sync_enabled").
			Joins("JOIN p_account_github ON p_account_github.user_id = p_user.id").
			Where("p_user.id = ?", user.ID).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errGitHubNotLinked
		}
		if err != nil {
			return err
		}
		var avatarID *int64
		if enabled {
			avatarID = &row.GitHubID
		}
		result = githubAvatarPreference{AvatarSync: enabled, Avatar: dbr.ObjectURL(dbr.AvatarReference(row.Avatar, avatarID))}
		changed = row.SyncEnabled != enabled
		if !changed {
			return nil
		}
		if err := tx.Table("p_user").Where("id = ?", user.ID).Update("github_avatar_id", avatarID).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "github.avatar_sync", "user", user.ID, row.SyncEnabled, enabled)
	})
	if err == nil && changed {
		expireGitHubAvatarCaches(session.ID, session.Username)
	}
	return result, err
}

func expireGitHubAvatarCaches(uid int64, username string) {
	if _ac == nil {
		return
	}
	if err := cache.NewBaseCacheEvent(_ac).ExpireUserData(uid, username); err != nil {
		logrus.WithError(err).Warn("GitHub avatar: expire user profile cache")
	}
	// Profile post lists cache the rendered author, independently of profile data.
	if err := _ac.DelAny(fmt.Sprintf("%s%d:*", conf.PrefixUserTweets, uid)); err != nil {
		logrus.WithError(err).Warn("GitHub avatar: expire user posts cache")
	}
}
