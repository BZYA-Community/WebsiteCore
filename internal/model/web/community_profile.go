package web

import "github.com/BZYA-Community/WebsiteCore/internal/core"

type EditProfileReq struct {
	BaseInfo   `json:"-" form:"-" binding:"-"`
	About      *core.About             `json:"about"`
	Visibility *core.ProfileVisibility `json:"visibility"`
}
type (
	CommunityProfileResp = core.CommunityProfile
	MyProfileReq         struct {
		BaseInfo `json:"-" form:"-" binding:"-"`
	}
)
