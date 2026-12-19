package xerror

import (
	"net/http"
	"testing"
)

func TestHttpStatusCodeAuthenticationAndPermission(t *testing.T) {
	for code, want := range map[int]int{
		20004: http.StatusBadRequest, 23001: http.StatusServiceUnavailable, 23002: http.StatusTooManyRequests,
		23003: http.StatusBadRequest, 23004: http.StatusBadRequest, 23007: http.StatusBadRequest, 23008: http.StatusBadRequest,
		20006: http.StatusUnauthorized,
		20007: http.StatusForbidden,
		30018: http.StatusForbidden,
		30019: http.StatusBadRequest,
		30021: http.StatusNotFound,
		30024: http.StatusBadRequest,
		50004: http.StatusBadRequest,
		50006: http.StatusForbidden,
		50008: http.StatusConflict,
		50010: http.StatusConflict,
	} {
		status, gotCode := HttpStatusCode(NewError(code, "test"))
		if status != want || gotCode != code {
			t.Errorf("code %d: got HTTP %d and code %d, want HTTP %d", code, status, gotCode, want)
		}
	}
}
