package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type ManagedLabel struct {
	ID       int64  `json:"id"`
	Scope    string `json:"scope"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	English  string `json:"english"`
	Sort     int    `json:"sort"`
	Active   bool   `json:"active"`
	Revision int    `json:"revision"`
}
type LabelList struct {
	Items []*ManagedLabel `json:"items"`
}

type RewardItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Image       string `json:"image"`
	Category    string `json:"category"`
	Cost        int64  `json:"cost"`
	Stock       int    `json:"stock"`
	PerUser     int    `json:"per_user"`
	Active      bool   `json:"active"`
	Revision    int    `json:"revision"`
	Claimed     int    `gorm:"->;-:migration" json:"claimed"`
	Mine        int    `gorm:"->;-:migration" json:"mine"`
}
type RewardOrder struct {
	ID         int64  `json:"id"`
	ItemID     int64  `json:"item_id"`
	UserID     int64  `json:"user_id"`
	RequestKey string `json:"-"`
	Name       string `json:"name"`
	Cost       int64  `json:"cost"`
	State      string `json:"state"`
	CreatedOn  int64  `json:"created_on"`
	UpdatedOn  int64  `json:"updated_on"`
}
type RewardList struct {
	Items  []*RewardItem  `json:"items"`
	Orders []*RewardOrder `json:"orders"`
	More   bool           `json:"has_more"`
}
type RewardClaim struct {
	ItemID     int64  `json:"item_id" binding:"required,gt=0"`
	Revision   int    `json:"revision" binding:"required,gt=0"`
	RequestKey string `json:"request_key" binding:"required,min=16,max=64"`
}
type MaterialLibrary struct {
	Items []LibraryAsset `json:"items"`
	More  bool           `json:"has_more"`
}
type LibraryAsset struct {
	AttachmentID int64  `json:"attachment_id"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	MimeType     string `json:"mime_type"`
	FileSize     int64  `json:"file_size"`
}
type OperationsService interface {
	ReportService
	ManagedLabels(context.Context, *ms.User) (*LabelList, error)
	SaveLabel(context.Context, *ms.User, ManagedLabel) (*ManagedLabel, error)
	RewardCatalog(context.Context, *ms.User, bool, int) (*RewardList, error)
	SaveReward(context.Context, *ms.User, RewardItem) (*RewardItem, error)
	ClaimReward(context.Context, *ms.User, RewardClaim) (*RewardOrder, error)
	SettleReward(context.Context, *ms.User, int64, string) (*RewardOrder, error)
	MaterialLibrary(context.Context, *ms.User, string, int) (*MaterialLibrary, error)
}
