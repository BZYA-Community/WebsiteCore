package web

import (
	"path"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
)

func (s *communityLooseSrv) Labels(r *web.MySubmissionsReq) (*web.LabelListResp, error) {
	res, err := s.Ds.ManagedLabels(r.Context, r.User)
	return res, reviewError(err)
}

func (s *communityPrivSrv) SaveLabel(r *web.SaveLabelReq) (*web.LabelResp, error) {
	res, err := s.Ds.SaveLabel(r.Context, r.User, r.ManagedLabel)
	return res, reviewError(err)
}

func (s *communityPrivSrv) Rewards(r *web.MySubmissionsReq) (*web.RewardListResp, error) {
	res, err := s.Ds.RewardCatalog(r.Context, r.User, false, r.Offset)
	return res, reviewError(err)
}

func (s *communityPrivSrv) ManageRewards(r *web.MySubmissionsReq) (*web.RewardListResp, error) {
	res, err := s.Ds.RewardCatalog(r.Context, r.User, true, r.Offset)
	return res, reviewError(err)
}

func (s *communityPrivSrv) SaveReward(r *web.SaveRewardReq) (*web.RewardResp, error) {
	in := r.RewardItem
	if in.Image != "" {
		if err := s.Ds.CheckAttachment(in.Image); err != nil {
			return nil, reviewError(authz.ErrInvalid)
		}
		key := s.oss.ObjectKey(in.Image)
		if !strings.HasPrefix(key, "public/image/") || path.Clean(key) != key || strings.ContainsAny(key, "%?#\\") {
			return nil, reviewError(authz.ErrInvalid)
		}
		in.Image = key
	}
	res, err := s.Ds.SaveReward(r.Context, r.User, in)
	return res, reviewError(err)
}

func (s *communityPrivSrv) RedeemReward(r *web.ClaimReq) (*web.OrderResp, error) {
	res, err := s.Ds.ClaimReward(r.Context, r.User, r.RewardClaim)
	return res, reviewError(err)
}

func (s *communityPrivSrv) SettleReward(r *web.SettleReq) (*web.OrderResp, error) {
	res, err := s.Ds.SettleReward(r.Context, r.User, r.ID, r.State)
	return res, reviewError(err)
}

func (s *communityPrivSrv) Materials(r *web.MaterialsReq) (*web.MaterialsResp, error) {
	res, err := s.Ds.MaterialLibrary(r.Context, r.User, r.Search, r.Offset)
	return res, reviewError(err)
}
