package web

import "github.com/BZYA-Community/WebsiteCore/internal/model/web"

func (s *communityPrivSrv) ReportContent(r *web.ReportReq) (*web.ReportResp, error) {
	res, err := s.Ds.ReportContent(r.Context, r.User, r.ReportInput)
	return res, reviewError(err)
}

func (s *communityPrivSrv) Reports(r *web.ReportsReq) (*web.ReportsResp, error) {
	res, err := s.Ds.Reports(r.Context, r.User, r.Closed, r.Offset)
	return res, reviewError(err)
}

func (s *communityPrivSrv) ResolveReport(r *web.ReportReq) (*web.ReportResp, error) {
	res, err := s.Ds.ResolveReport(r.Context, r.User, r.ReportInput)
	return res, reviewError(err)
}
