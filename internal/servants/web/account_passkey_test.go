package web

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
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

func TestDiscoverablePasskeyIgnoresUnusedClientExtensions(t *testing.T) {
	const rpID = "forum.example.test"
	const origin = "https://" + rpID
	const verifiedFlags = protocol.FlagUserPresent | protocol.FlagUserVerified
	config, err := accountsecurity.NewConfig(&conf.AccountSecurityConf{PasskeyOrigin: origin, PasskeyRPID: rpID})
	if err != nil {
		t.Fatal(err)
	}
	_, session, err := config.WebAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		t.Fatal(err)
	}
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256)},
		Curve:         int64(webauthncose.P256),
		XCoord:        privateKey.X.FillBytes(make([]byte, 32)),
		YCoord:        privateKey.Y.FillBytes(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	credentialID := []byte("synthetic-credential")
	principal := &passkeyPrincipal{
		handle: []byte("synthetic-account"),
		credentials: []webauthn.Credential{{
			ID: credentialID, PublicKey: publicKey, Flags: webauthn.NewCredentialFlags(verifiedFlags),
		}},
	}
	clientData, err := json.Marshal(protocol.CollectedClientData{Type: protocol.AssertCeremony, Challenge: session.Challenge, Origin: origin})
	if err != nil {
		t.Fatal(err)
	}
	clientDataHash := sha256.Sum256(clientData)
	assertion := func(t *testing.T, relyingPartyID string, flags protocol.AuthenticatorFlags, tamperSignature bool) *protocol.ParsedCredentialAssertionData {
		t.Helper()
		// An assertion's authenticator data is the RP ID hash, flags and signature counter.
		rpHash := sha256.Sum256([]byte(relyingPartyID))
		authData := append(rpHash[:], byte(flags))
		authData = binary.BigEndian.AppendUint32(authData, 1)
		signedData := append(bytes.Clone(authData), clientDataHash[:]...)
		digest := sha256.Sum256(signedData)
		signature, err := ecdsa.SignASN1(rand.Reader, privateKey, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		if tamperSignature {
			signature[len(signature)-1] ^= 1
		}
		isDiscoverable := true
		response := protocol.CredentialAssertionResponse{
			PublicKeyCredential: protocol.PublicKeyCredential{
				Credential:             protocol.Credential{ID: base64.RawURLEncoding.EncodeToString(credentialID), Type: string(protocol.PublicKeyCredentialType)},
				RawID:                  credentialID,
				ClientExtensionResults: protocol.AuthenticationExtensionsClientOutputs{CredProps: &protocol.CredentialPropertiesOutput{RK: &isDiscoverable}},
			},
			AssertionResponse: protocol.AuthenticatorAssertionResponse{
				AuthenticatorResponse: protocol.AuthenticatorResponse{ClientDataJSON: clientData},
				AuthenticatorData:     authData,
				Signature:             signature,
				UserHandle:            principal.handle,
			},
		}
		parsed, err := response.Parse()
		if err != nil {
			t.Fatal(err)
		}
		return parsed
	}

	parsed := assertion(t, rpID, verifiedFlags, false)
	_, _, err = config.WebAuthn.ValidatePasskeyLogin(func(_, _ []byte) (webauthn.User, error) {
		return principal, nil
	}, *session, parsed)
	if stage := passkeyVerificationStage(err); stage != "client_extension_outputs" {
		t.Fatalf("expected the stock verifier to reject the unsolicited output, got %s: %v", stage, err)
	}
	verified, err := verifyDiscoverablePasskey(config.WebAuthn, principal, *session, parsed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(verified.ID, credentialID) || !verified.Flags.UserVerified || verified.Authenticator.SignCount != 1 {
		t.Fatalf("the verifier did not preserve the signed credential identity, flags and counter: %+v", verified)
	}
	if parsed.ClientExtensionResults.CredProps == nil {
		t.Fatal("the verifier modified its caller's parsed assertion")
	}
	withRequestedExtension := *session
	withRequestedExtension.Extensions.Requested = []string{protocol.ExtensionPRF}
	if _, err := verifyDiscoverablePasskey(config.WebAuthn, principal, withRequestedExtension, parsed); passkeyVerificationStage(err) != "client_extension_outputs" {
		t.Fatalf("a session with requested extensions must still reject unrelated outputs: %v", err)
	}
	t.Run("unsolicited appid", func(t *testing.T) {
		appIDUsed := true
		valid := assertion(t, rpID, verifiedFlags, false)
		valid.ClientExtensionResults.AppID = &appIDUsed
		if _, err := verifyDiscoverablePasskey(config.WebAuthn, principal, *session, valid); err != nil {
			t.Fatalf("unsolicited appid interfered with a valid RP ID: %v", err)
		}
		wrongRP := assertion(t, "legacy.example.test", verifiedFlags, false)
		wrongRP.ClientExtensionResults.AppID = &appIDUsed
		if _, err := verifyDiscoverablePasskey(config.WebAuthn, principal, *session, wrongRP); passkeyVerificationStage(err) != "rp_id_verification" {
			t.Fatalf("unsolicited appid must not permit a different RP ID: %v", err)
		}
	})

	for _, test := range []struct {
		stage        string
		rpID         string
		flags        protocol.AuthenticatorFlags
		badSignature bool
	}{
		{stage: "signature_verification", rpID: rpID, flags: verifiedFlags, badSignature: true},
		{stage: "rp_id_verification", rpID: "other.example.test", flags: verifiedFlags},
		{stage: "user_verification", rpID: rpID, flags: protocol.FlagUserPresent},
	} {
		t.Run(test.stage, func(t *testing.T) {
			parsed := assertion(t, test.rpID, test.flags, test.badSignature)
			if _, err := verifyDiscoverablePasskey(config.WebAuthn, principal, *session, parsed); passkeyVerificationStage(err) != test.stage {
				t.Fatalf("expected rejection at %s, got %v", test.stage, err)
			}
		})
	}
}

func TestPasskeyEnrollmentLimit(t *testing.T) {
	p := &passkeyPrincipal{}
	if !p.canEnroll(nil) || p.canEnroll([]byte{1}) {
		t.Fatal("an empty account can add a key but cannot replace one")
	}
	for i := range maxAccountPasskeys {
		p.credentials = append(p.credentials, webauthn.Credential{ID: []byte{byte(i)}})
	}
	if p.canEnroll(nil) || !p.canEnroll([]byte{0}) || p.canEnroll([]byte{255}) {
		t.Fatal("at the limit only an existing credential can be replaced")
	}
	p.credentials = p.credentials[1:]
	if p.canEnroll([]byte{0}) {
		t.Fatal("a replacement cannot complete after the old key has been removed")
	}
}

func TestPasskeyLabel(t *testing.T) {
	if !validPasskeyLabel("笔记本电脑") || validPasskeyLabel("") || validPasskeyLabel("first\nsecond") ||
		validPasskeyLabel(strings.Repeat("字", 65)) || !validPasskeyLabel(strings.Repeat("字", 64)) {
		t.Fatal("passkey labels must be printable names of up to 64 characters")
	}
}
