// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package core

import (
	"context"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// SecurityService 安全相关服务
type SecurityService interface {
	SendContactCode(ctx context.Context, userID int64, mode, address, ip string) error
	VerifyContactCode(ctx context.Context, userID int64, mode, address, code string) error
	VerifyPhoneWithCredentials(ctx context.Context, userID int64, address, code string, confirmation PhoneEnrollmentConfirmation) error
	SendInitialPasswordCode(ctx context.Context, userID int64, sessionSalt, ip string) error
	SetInitialPassword(ctx context.Context, userID int64, proof InitialPasswordProof) error
	SendPhoneLoginCode(ctx context.Context, phone, ip string) error
	VerifyPhoneLoginCode(ctx context.Context, phone, code string) (PhoneLoginIdentity, error)
	SendPasswordRecoveryCode(ctx context.Context, username, phone, ip string) error
	VerifyPasswordRecoveryCode(ctx context.Context, username, phone, code string) (PasswordResetGrant, error)
	ResetRecoveredPassword(ctx context.Context, ticket, passwordHash, newSalt string, verify func(*ms.AccountTOTP) error) (int64, error)
}

type PasswordResetGrant struct {
	Ticket       string `json:"ticket"`
	TOTPRequired bool   `json:"totp_required"`
}

// PhoneLoginIdentity is an internal first factor, never an API response.
type PhoneLoginIdentity struct {
	UserID                int64
	Username, SessionSalt string
}

type PhoneEnrollmentConfirmation struct {
	PreviousPhone, SessionSalt string
}

type InitialPasswordProof struct {
	SessionSalt, Code, PasswordHash, NewSalt string
}

// AttachmentCheckService 附件检测服务
type AttachmentCheckService interface {
	CheckAttachment(uri string) error
}

// PhoneVerifyService 手机验证服务
type PhoneVerifyService interface {
	SendPhoneCaptcha(phone string, captcha string, expire time.Duration) error
}
