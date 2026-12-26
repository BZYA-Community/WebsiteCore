package xerror

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestHttpStatusCodeUnwrapsErrors(t *testing.T) {
	status, code := HttpStatusCode(fmt.Errorf("outer: %w", NewError(20007, "denied")))
	if status != http.StatusForbidden || code != 20007 {
		t.Fatalf("wrapped error: got HTTP %d and code %d, want HTTP %d and code 20007", status, code, http.StatusForbidden)
	}
	status, code = HttpStatusCode(errors.Join(errors.New("other"), NewError(30021, "missing")))
	if status != http.StatusNotFound || code != 30021 {
		t.Fatalf("joined error: got HTTP %d and code %d, want HTTP %d and code 30021", status, code, http.StatusNotFound)
	}
}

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
