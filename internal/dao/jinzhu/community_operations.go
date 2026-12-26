package jinzhu

import (
	"context"
	"crypto/rand"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var managedScopes = []string{"subject", "article", "program", "project_tag", "article_tag", "topic", "skill", "interest"}

func (s *communitySrv) ManagedLabels(ctx context.Context, actor *ms.User) (*core.LabelList, error) {
	db := s.db.WithContext(ctx)
	// Historical subjects and categories have to resolve after archival.
	// Curated suggestions are not part of the historical record.
	allowed := false
	if actor != nil && actor.Model != nil && actor.ID > 0 {
		u, err := authorStub(actor.ID).Get(db)
		if err != nil {
			return nil, err
		}
		allowed = u.HasPermission(authz.TaxonomyManage)
	}
	rows := &core.LabelList{Items: []*core.ManagedLabel{}}
	if !allowed {
		db = db.Where("active OR scope IN ('subject','article','program')")
	}
	err := db.Order("scope,sort,id").Find(&rows.Items).Error
	return rows, err
}

func validLabelName(s string, n int) bool {
	return s != "" && utf8.RuneCountInString(s) <= n && !strings.ContainsFunc(s, unicode.IsControl)
}

func (s *communitySrv) SaveLabel(ctx context.Context, actor *ms.User, in core.ManagedLabel) (*core.ManagedLabel, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.English = strings.TrimSpace(in.English)
	if !slices.Contains(managedScopes, in.Scope) || in.ID < 0 || in.Sort < 0 || in.Sort > 9999 || !validLabelName(in.Name, 40) || (in.English != "" && !validLabelName(in.English, 80)) {
		return nil, authz.ErrInvalid
	}
	if !slices.Contains(managedScopes[:3], in.Scope) && (!validLabelName(in.Name, 28) || strings.ContainsAny(in.Name, ",，、#＃")) {
		return nil, authz.ErrInvalid
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := lockIdentityPolicy(tx, actor, authz.TaxonomyManage)
		if err != nil {
			return err
		}
		var count int64
		if err = tx.Model(&core.ManagedLabel{}).Where("scope=? AND lower(name)=lower(?) AND id<>?", in.Scope, in.Name, in.ID).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return authz.ErrInvalid
		}
		if in.ID == 0 {
			if in.Revision != 0 || in.Code != "" {
				return authz.ErrInvalid
			}
			in.Code = "c_" + strings.ToLower(rand.Text()[:12])
			if in.Scope == "subject" {
				var num int64
				if err = tx.Raw(communitySQL(tx, "SELECT nextval('$.managed_subject_seq')")).Scan(&num).Error; err != nil {
					return err
				}
				in.Code = strconv.FormatInt(num, 10)
			}
			in.Revision = 1
			if err = tx.Create(&in).Error; err != nil {
				return err
			}
			return dbr.AppendOperationLog(tx, u.ID, "create", "managed_label", in.ID, nil, in)
		}
		var old core.ManagedLabel
		if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, in.ID).Error; err != nil {
			return err
		}
		if old.Scope != in.Scope || in.Revision != old.Revision || (in.Code != "" && in.Code != old.Code) {
			return authz.ErrInvalid
		}
		in.Code = old.Code
		in.Revision++
		if err = tx.Save(&in).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, u.ID, "update", "managed_label", in.ID, old, in)
	})
	return &in, err
}

func checkLabel(tx *gorm.DB, scope, code string) error {
	var label core.ManagedLabel
	if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("scope=? AND code=? AND active", scope, code).Take(&label).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return authz.ErrInvalid
		}
		return err
	}
	return nil
}

func checkSubject(tx *gorm.DB, n int) error {
	if n == 0 {
		return nil
	}
	return checkLabel(tx, "subject", strconv.Itoa(n))
}

func (s *communitySrv) RewardCatalog(ctx context.Context, actor *ms.User, manage bool, offset int) (*core.RewardList, error) {
	if offset < 0 || offset > 10000 {
		return nil, authz.ErrInvalid
	}
	db := s.db.WithContext(ctx)
	grant := authz.PostView
	if manage {
		grant = authz.RewardManage
	}
	uid, err := communityViewer(db, actor, grant)
	if err != nil || uid == 0 {
		return nil, authz.ErrDenied
	}
	out := &core.RewardList{Items: []*core.RewardItem{}, Orders: []*core.RewardOrder{}}
	const query = `SELECT i.*, count(o.id) AS claimed,count(o.id) FILTER(WHERE o.user_id=?) AS mine
 FROM $.reward_item i LEFT JOIN $.reward_order o ON o.item_id=i.id AND o.state<>'cancelled'
 WHERE i.active OR ? GROUP BY i.id ORDER BY i.active DESC,i.id DESC`
	if err = db.Raw(communitySQL(db, query), uid, manage).Scan(&out.Items).Error; err != nil {
		return nil, err
	}
	for _, r := range out.Items {
		if r.Image != "" {
			r.Image = dbr.ObjectURL(r.Image)
		}
	}
	if !manage {
		db = db.Where("user_id=?", uid)
	}
	if err = db.Order("id DESC").Offset(offset).Limit(41).Find(&out.Orders).Error; err != nil {
		return nil, err
	}
	if len(out.Orders) > 40 {
		out.Orders = out.Orders[:40]
		out.More = true
	}
	return out, nil
}

func (s *communitySrv) SaveReward(ctx context.Context, actor *ms.User, in core.RewardItem) (*core.RewardItem, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.ID < 0 || !validLabelName(in.Name, 80) || utf8.RuneCountInString(in.Description) > 800 || !slices.Contains([]string{"api", "merch", "other"}, in.Category) || in.Cost < 1 || in.Cost > 1000000 || in.Stock < 0 || in.Stock > 1000000 || in.PerUser < 1 || in.PerUser > 10000 {
		return nil, authz.ErrInvalid
	}
	in.Claimed, in.Mine = 0, 0
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := lockIdentityPolicy(tx, actor, authz.RewardManage)
		if err != nil {
			return err
		}
		var old core.RewardItem
		if in.ID > 0 {
			if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, in.ID).Error; err != nil {
				return err
			}
			var reserved int64
			if err = tx.Model(&core.RewardOrder{}).Where("item_id=? AND state<>'cancelled'", in.ID).Count(&reserved).Error; err != nil {
				return err
			}
			if reserved > int64(in.Stock) {
				return authz.ErrInvalid
			}
		}
		if old.Revision != in.Revision {
			return authz.ErrInvalid
		}
		if in.Image != "" && in.Image != old.Image {
			if !u.HasPermission(authz.ContentUpload) || !strings.HasPrefix(in.Image, "public/image/") {
				return authz.ErrDenied
			}
			var count int64
			if err = tx.Model(&ms.Attachment{}).Where("user_id=? AND content=? AND is_del=0", u.ID, in.Image).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return authz.ErrInvalid
			}
		}
		in.Revision++
		if in.ID == 0 {
			if err = tx.Create(&in).Error; err != nil {
				return err
			}
			return dbr.AppendOperationLog(tx, u.ID, "create", "reward_item", in.ID, nil, in)
		}
		if err = tx.Save(&in).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, u.ID, "update", "reward_item", in.ID, old, in)
	})
	if err == nil && in.Image != "" {
		in.Image = dbr.ObjectURL(in.Image)
	}
	return &in, err
}

var claimKey = regexp.MustCompile(`^[a-zA-Z0-9_-]{16,64}$`)

func (s *communitySrv) ClaimReward(ctx context.Context, actor *ms.User, in core.RewardClaim) (*core.RewardOrder, error) {
	if !claimKey.MatchString(in.RequestKey) || in.ItemID <= 0 || in.Revision <= 0 {
		return nil, authz.ErrInvalid
	}
	var order core.RewardOrder
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize all wallet spends by user and all reservations by item.
		u, err := lockCommunityActor(tx, actor, authz.CommunityInteract)
		if err != nil {
			return err
		}
		if !u.HasPermission(authz.PostView) {
			return authz.ErrDenied
		}
		if err = tx.Where("user_id=? AND request_key=?", u.ID, in.RequestKey).Limit(1).Find(&order).Error; err != nil {
			return err
		}
		if order.ID > 0 {
			if order.ItemID != in.ItemID {
				return authz.ErrInvalid
			}
			return nil
		}
		var item core.RewardItem
		if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, in.ItemID).Error; err != nil {
			return err
		}
		if !item.Active || item.Revision != in.Revision {
			return authz.ErrInvalid
		}
		var tally struct {
			Claimed int
			Mine    int
		}
		if err = tx.Model(&core.RewardOrder{}).Select("count(*) AS claimed,count(*) FILTER(WHERE user_id=?) AS mine", u.ID).Where("item_id=? AND state<>'cancelled'", item.ID).Scan(&tally).Error; err != nil {
			return err
		}
		if tally.Claimed >= item.Stock || tally.Mine >= item.PerUser {
			return authz.ErrInvalid
		}
		wallet, err := pointTotals(tx, u.ID)
		if err != nil {
			return err
		}
		if wallet.Balance < item.Cost {
			return authz.ErrInvalid
		}
		if err = recordEarned(tx, u.ID, wallet.Earned); err != nil {
			return err
		}
		now := time.Now().Unix()
		order = core.RewardOrder{ItemID: item.ID, UserID: u.ID, RequestKey: in.RequestKey, Cost: item.Cost, Name: item.Name, State: "pending", CreatedOn: now, UpdatedOn: now}
		return tx.Create(&order).Error
	})
	return &order, err
}

func (s *communitySrv) SettleReward(ctx context.Context, actor *ms.User, id int64, state string) (*core.RewardOrder, error) {
	if id <= 0 || (state != "cancelled" && state != "fulfilled") {
		return nil, authz.ErrInvalid
	}
	var order core.RewardOrder
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := lockIdentityPolicy(tx, actor, authz.RewardManage)
		if err != nil {
			return err
		}
		if err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, id).Error; err != nil {
			return err
		}
		if order.State != "pending" {
			return authz.ErrInvalid
		}
		old := order
		order.State, order.UpdatedOn = state, time.Now().Unix()
		if err = tx.Save(&order).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, u.ID, "update", "reward_order", id, old, order)
	})
	return &order, err
}

// Only verified, finalized course assets may be reused. URLs and object keys
// never reach the picker. Course downloads still go through the lesson ACL.
func (s *communitySrv) MaterialLibrary(ctx context.Context, actor *ms.User, query string, offset int) (*core.MaterialLibrary, error) {
	if !conf.CoursesEnabled() || actor == nil || actor.Model == nil {
		return nil, authz.ErrDenied
	}
	if offset < 0 || offset > 10000 || utf8.RuneCountInString(query) > 100 {
		return nil, authz.ErrInvalid
	}
	db := s.db.WithContext(ctx)
	u, err := uploadActor(db, actor.ID)
	if err != nil {
		return nil, err
	}
	q := db.Model(&ms.Attachment{}).Where("is_del=0 AND verified AND purpose IN ('course_resource','course_attachment') AND content<>'' AND content NOT LIKE 'attachment/course/staging/%' AND file_size>0 AND mime_type<>''")
	// A global editor can preserve others' attachments in place, but cannot
	// claim a different uploader's verified files by their numeric IDs.
	q = q.Where("user_id=?", u.ID)
	if query = strings.TrimSpace(query); query != "" {
		q = q.Where("strpos(lower(name),lower(?))>0", query)
	}
	var items []*ms.Attachment
	if err = q.Order("id DESC").Offset(offset).Limit(41).Find(&items).Error; err != nil {
		return nil, err
	}
	result := &core.MaterialLibrary{Items: []core.LibraryAsset{}, More: len(items) > 40}
	for _, item := range items[:min(len(items), 40)] {
		kind := strings.TrimPrefix(item.Purpose, "course_")
		if !courseAttachmentValid(item, kind) {
			continue
		}
		result.Items = append(result.Items, core.LibraryAsset{AttachmentID: item.ID, Name: item.Name, Kind: kind, FileSize: item.FileSize, MimeType: item.MimeType})
	}
	return result, nil
}
