// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package xerror

import (
	"fmt"
	"net/http"
	"strings"
)

// codes = map[int]string{}

type Error struct {
	code    int
	msg     string
	details []string
}

type ValidError struct {
	Message string
}

type ValidErrors []*ValidError

func (v *ValidError) Error() string {
	return v.Message
}

func (v ValidErrors) Error() string {
	return strings.Join(v.Errors(), ",")
}

func (v ValidErrors) Errors() []string {
	var errs []string
	for _, err := range v {
		errs = append(errs, err.Error())
	}
	return errs
}

func NewError(code int, msg string) *Error {
	// if _, ok := codes[code]; ok {
	// 	panic(fmt.Sprintf("错误码 %d 已经存在，请更换一个", code))
	// }
	// codes[code] = msg
	return &Error{code: code, msg: msg}
}

func (e *Error) Error() string {
	return fmt.Sprintf("错误码: %d, 错误信息: %s", e.StatusCode(), e.Msg())
}

func (e *Error) StatusCode() int {
	return e.code
}

func (e *Error) Msg() string {
	return e.msg
}

func (e *Error) Msgf(args []any) string {
	return fmt.Sprintf(e.msg, args...)
}

func (e *Error) Details() []string {
	return e.details
}

func (e *Error) WithDetails(details ...string) *Error {
	newError := *e
	newError.details = []string{}
	newError.details = append(newError.details, details...)

	return &newError
}

// errorCode extracts the application status code from e, unwrapping wrapped
// errors (single or joined) until a StatusCode implementation is found.
func errorCode(e error) (int, bool) {
	for {
		if x, ok := e.(interface{ StatusCode() int }); ok {
			return x.StatusCode(), true
		}
		switch x := e.(type) {
		case interface{ Unwrap() error }:
			e = x.Unwrap()
			if e == nil {
				return 0, false
			}
		case interface{ Unwrap() []error }:
			for _, err := range x.Unwrap() {
				if err == nil {
					continue
				}
				if code, ok := errorCode(err); ok {
					return code, true
				}
			}
			return 0, false
		default:
			return 0, false
		}
	}
}

func HttpStatusCode(e error) (statusCode int, code int) {
	var ok bool
	statusCode = http.StatusInternalServerError
	if code, ok = errorCode(e); !ok {
		return
	}
	switch code {
	case Success.StatusCode():
		statusCode = http.StatusOK
	case ServerError.StatusCode():
		statusCode = http.StatusInternalServerError
	case InvalidParams.StatusCode():
		statusCode = http.StatusBadRequest
	case 10201, 10202, 10203: // Invalid upload type, size, or image data.
		statusCode = http.StatusBadRequest
	case 10204, 10205: // Content rejected by automatic moderation.
		statusCode = http.StatusUnprocessableEntity
	case UnauthorizedAuthNotExist.StatusCode(),
		UnauthorizedAuthFailed.StatusCode(),
		UnauthorizedTokenError.StatusCode(),
		UnauthorizedTokenGenerate.StatusCode(),
		UnauthorizedTokenTimeout.StatusCode(), 20006: // Disabled accounts cannot authenticate.
		statusCode = http.StatusUnauthorized
	case TooManyRequests.StatusCode(), 23002, 23204, 50005:
		statusCode = http.StatusTooManyRequests
	case 20007, 20022, 20023, 23101, 30018, 50006, 50007, 50009:
		// 无权限执行请求/无管理权限/无审核权限/功能未启用
		statusCode = http.StatusForbidden
	case 10206, 23001, 23102, 23202, 23302, 23306, 23312, 30028:
		statusCode = http.StatusServiceUnavailable
	case 11003:
		// 运维角色保护(web.ErrRoleChangeNoPermission) 非运维账号无权变更 HTTP映射403
		statusCode = http.StatusForbidden
	case 20001, 20002, 20003, 20004, 23003, 23004, 23007, 23008, 23201, 23203, 23301, 23311:
		// 注册用户名校验(已存在/长度/字符) 属客户端输入问题 HTTP映射400
		statusCode = http.StatusBadRequest
	case 30016, 30017, 30019, 30024, 30027, 30029, 50004:
		// Invalid text or other user-supplied content.
		statusCode = http.StatusBadRequest
	case 20021, 30021, 23304, 23314:
		statusCode = http.StatusNotFound
	case 23303, 23305, 23313, 23315, 50008, 50010:
		statusCode = http.StatusConflict
	case 70003, 70004, 70005, 70006, 70010:
		// 课程模块客户端输入问题(不存在/讲师无效/分组非空/视频无效) HTTP映射400
		statusCode = http.StatusBadRequest
	}
	return
}
