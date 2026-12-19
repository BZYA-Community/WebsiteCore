// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

// Package ms contain core data service interface type
// model define for gorm adapter
package ms

import (
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
)

const (
	UserStatusNormal = dbr.UserStatusNormal
	UserStatusClosed = dbr.UserStatusClosed

	PostAuditPending  = dbr.PostAuditPending
	PostAuditApproved = dbr.PostAuditApproved
	PostAuditRejected = dbr.PostAuditRejected
)

type (
	User                 = dbr.User
	GroupBadge           = dbr.GroupBadge
	IdentityGroup        = dbr.IdentityGroup
	IdentityOperationLog = dbr.IdentityOperationLog
	Post                 = dbr.Post
	PostAuditT           = dbr.PostAuditT
	ConditionsT          = dbr.ConditionsT
	PostFormated         = dbr.PostFormated
	UserFormated         = dbr.UserFormated
	PostContentFormated  = dbr.PostContentFormated
	AuditLog             = dbr.AuditLog
	AuditCommentRow      = dbr.AuditCommentRow
	UserRoleLog          = dbr.UserRoleLog
	Model                = dbr.Model
)
