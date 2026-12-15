// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"context"

	"github.com/gin-gonic/gin"
)

type GetCaptchaResp struct {
	Id      string `json:"id"`
	Content string `json:"b64s"`
}

type SendCaptchaReq struct {
	Phone        string `json:"phone" form:"phone" binding:"required"`
	ImgCaptcha   string `json:"img_captcha" form:"img_captcha" binding:"required"`
	ImgCaptchaID string `json:"img_captcha_id" form:"img_captcha_id" binding:"required"`
}

type LoginReq struct {
	Username           string          `json:"username" form:"username" binding:"required"`
	Password           string          `json:"password" form:"password" binding:"required"`
	CaptchaVerifyParam string          `json:"captcha_verify_param" form:"captcha_verify_param"`
	RequestContext     context.Context `json:"-" form:"-" binding:"-"`
}

func (r *LoginReq) Bind(c *gin.Context) error {
	r.RequestContext = c.Request.Context()
	return bindAny(c, r)
}

type LoginResp struct {
	Token           string `json:"token,omitempty"`
	TwoFactorTicket string `json:"two_factor_ticket,omitempty"`
}

type RegisterReq struct {
	Username           string          `json:"username" form:"username" binding:"required"`
	Password           string          `json:"password" form:"password" binding:"required"`
	CaptchaVerifyParam string          `json:"captcha_verify_param" form:"captcha_verify_param"`
	RequestContext     context.Context `json:"-" form:"-" binding:"-"`
}

func (r *RegisterReq) Bind(c *gin.Context) error {
	r.RequestContext = c.Request.Context()
	return bindAny(c, r)
}

type RegisterResp struct {
	UserId   int64  `json:"id"`
	Username string `json:"username"`
	Token    string `json:"token,omitempty"`
}
