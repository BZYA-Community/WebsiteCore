package web

import (
	"errors"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
)

func TestPasskeyVerificationStage(t *testing.T) {
	for _, tc := range []struct {
		err   error
		stage string
	}{
		{protocol.ErrVerification.WithDetails("Error validating challenge").WithInfo("private challenge details"), "challenge_verification"},
		{protocol.ErrVerification.WithDetails("Error validating origin").WithInfo("private origin details"), "origin_verification"},
		{protocol.ErrVerification.WithInfo("RP Hash mismatch. Private hash details"), "rp_id_verification"},
		{protocol.ErrVerification.WithInfo("User verification required but flag not set by authenticator"), "user_verification"},
		{protocol.ErrAssertionSignature.WithDetails("private signature details"), "signature_verification"},
		{protocol.ErrBadRequest.WithDetails("Error validating the client extension outputs: private client data"), "client_extension_outputs"},
		{errors.New("private diagnostic"), "assertion_verification"},
	} {
		if got := passkeyVerificationStage(tc.err); got != tc.stage {
			t.Errorf("expected the safe stage label %q, got %q", tc.stage, got)
		}
	}
}
