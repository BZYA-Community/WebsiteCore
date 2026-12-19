package xerror

import (
	"net/http"
	"testing"
)

func TestHttpStatusCodeAuthenticationAndPermission(t *testing.T) {
	for code, want := range map[int]int{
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
