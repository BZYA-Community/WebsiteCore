package web

import (
	"errors"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
)

func TestGitHubAvatarSyncPreservesTheApprovedAvatar(t *testing.T) {
	s := newOAuthIdentityTest(t)
	ctx := t.Context()
	user := githubTestPasswordUser(t, s, "localavatar")
	identity := githubIdentity{ID: 9217, Login: "linked"}
	const publicGitHubAvatar = "https://avatars.githubusercontent.com/u/9217"
	const approvedAvatar = "public/avatar/first.png"
	const nextApprovedAvatar = "public/avatar/second.png"
	setApprovedAvatar := func(avatar string) {
		t.Helper()
		user.Avatar = avatar
		if err := user.Update(s.db, "avatar"); err != nil {
			t.Fatal(err)
		}
	}
	checkAvatars := func(local, display string) {
		t.Helper()
		var current dbr.User
		if err := s.db.First(&current, user.ID).Error; err != nil {
			t.Fatal(err)
		}
		if current.Avatar != local || current.Format().Avatar != display {
			t.Fatalf("stored avatar=%q, display=%q; want stored=%q, display=%q", current.Avatar, current.Format().Avatar, local, display)
		}
		profiles, err := current.ListUserInfoById(s.db, []int64{user.ID})
		if err != nil || len(profiles) != 1 || dbr.ObjectURL(profiles[0].Avatar) != display {
			t.Fatalf("batched user projection does not match the effective avatar: profiles=%v err=%v", profiles, err)
		}
	}
	setApprovedAvatar(approvedAvatar)
	if _, err := s.setGitHubAvatarSync(ctx, user, true); !errors.Is(err, errGitHubNotLinked) {
		t.Fatalf("unlinked user enabled GitHub avatar: %v", err)
	}
	if err := s.bindOAuth(ctx, githubProvider, user.ID, user.Salt, identity); err != nil {
		t.Fatal(err)
	}
	if status, err := s.githubLinkStatus(ctx, user); err != nil || !status.Linked || status.AvatarSync {
		t.Fatalf("link must leave avatar sync off: status=%+v err=%v", status, err)
	}
	response, err := s.setGitHubAvatarSync(ctx, user, true)
	if err != nil || !response.AvatarSync || response.Avatar != publicGitHubAvatar {
		t.Fatalf("enabled preference response=%+v err=%v", response, err)
	}
	checkAvatars(approvedAvatar, publicGitHubAvatar)
	setApprovedAvatar(nextApprovedAvatar)
	checkAvatars(nextApprovedAvatar, publicGitHubAvatar)
	response, err = s.setGitHubAvatarSync(ctx, user, false)
	if err != nil || response.AvatarSync || response.Avatar != dbr.ObjectURL(nextApprovedAvatar) {
		t.Fatalf("disabled preference did not restore the latest approved avatar: response=%+v err=%v", response, err)
	}
	checkAvatars(nextApprovedAvatar, dbr.ObjectURL(nextApprovedAvatar))
	if _, err = s.setGitHubAvatarSync(ctx, user, true); err != nil {
		t.Fatal(err)
	}
	if err = s.unlinkOAuth(ctx, githubProvider, user, securityProof{Password: "fixture-password"}); err != nil {
		t.Fatal(err)
	}
	checkAvatars(nextApprovedAvatar, dbr.ObjectURL(nextApprovedAvatar))
}
