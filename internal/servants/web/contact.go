package web

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"gorm.io/gorm"
)

func contactError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, core.ErrContactInvalid):
		return xerror.InvalidParams
	case errors.Is(err, core.ErrContactDisabled):
		return xerror.NewError(23001, "This verification channel is unavailable")
	case errors.Is(err, core.ErrContactRateLimited):
		return xerror.NewError(23002, "Too many verification requests; try again later")
	case errors.Is(err, core.ErrContactCode):
		return xerror.NewError(23003, "Invalid or expired verification code")
	case errors.Is(err, core.ErrContactInUse):
		return xerror.NewError(23004, "This contact address is already bound")
	case errors.Is(err, core.ErrContactChangeProof):
		return xerror.NewError(23008, "Confirm account credentials to bind or change your phone number")
	default:
		return xerror.ServerError
	}
}

func (s *coreSrv) SendContactCode(req *web.SendContactCodeReq) error {
	if req.User == nil || req.User.Model == nil || req.User.ID <= 0 {
		return web.ErrNoPermission
	}
	if req.Mode == "phone" {
		if !conf.PhoneVerificationAvailable() || (conf.VerificationMode() != "phone" && !req.User.OAuthSignup) {
			return contactError(core.ErrContactDisabled)
		}
		if err := checkWriteCaptcha(req.Context, s.captcha, postcaptcha.SMS, req.CaptchaVerifyParam); err != nil {
			return err
		}
	}
	return contactError(s.Ds.SendContactCode(req.Context, req.User.ID, req.Mode, req.Address, req.ClientIP))
}

func (s *coreSrv) VerifyContactCode(req *web.VerifyContactCodeReq) error {
	user := req.User
	phone := strings.TrimPrefix(strings.TrimSpace(req.Address), "+86")
	var err error
	if req.Mode == "phone" && strings.TrimPrefix(user.Phone, "+86") != phone && (user.Phone != "" || user.Password != "") {
		if s.security == nil {
			return errSecurityUnavailable
		}
		if req.Password == "" {
			return contactError(core.ErrContactChangeProof)
		}
		if err := s.security.rate(req.Context, "manage-proof", strconv.FormatInt(user.ID, 10), 8, 5*time.Minute); err != nil {
			return err
		}
		if err := s.security.db.WithContext(req.Context).Transaction(func(tx *gorm.DB) error {
			account, err := lockSecurityUser(tx, user.ID, &user.Salt)
			if err != nil {
				return err
			}
			return s.security.confirmPassword(tx, account, securityProof{Password: req.Password, Code: req.TOTPCode})
		}); err != nil {
			return err
		}
		err = s.Ds.VerifyPhoneWithCredentials(req.Context, user.ID, req.Address, req.Code,
			core.PhoneEnrollmentConfirmation{PreviousPhone: user.Phone, SessionSalt: user.Salt})
	} else {
		err = s.Ds.VerifyContactCode(req.Context, user.ID, req.Mode, req.Address, req.Code)
	}
	if err != nil {
		return contactError(err)
	}
	onChangeUsernameEvent(user.ID, user.Username)
	return nil
}

func maskEmail(address string) string {
	local, domain, ok := strings.Cut(address, "@")
	if !ok || local == "" {
		return ""
	}
	return string([]rune(local)[0]) + "***@" + domain
}
