// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package dbr

import "testing"

// The tests run without loaded configuration, which is the case this helper
// must survive: GetOssDomain() dereferences package-level settings, so an
// unconfigured process would otherwise panic while formatting a user.
func TestObjectURLWithoutConfiguration(t *testing.T) {
	for _, value := range []string{
		"public/image/cover.png",
		"attachment/course/resources/report.pdf",
		"",
	} {
		if got := ObjectURL(value); got != value {
			t.Fatalf("ObjectURL(%q) = %q, want the value unchanged", value, got)
		}
	}
}

// A stored value that is already a full URL must survive: historical rows keep
// working until the 0039 migration rewrites them.
func TestObjectURLKeepsAbsoluteURLs(t *testing.T) {
	for _, value := range []string{
		"https://storage.example.test/public/image/cover.png",
		"http://storage.example.test/public/image/cover.png",
		"https://images.example.test/project.png", // external reference
		"https://images.example.test/?url=https://storage.example.test/public/image/cover.png",
	} {
		if got := ObjectURL(value); got != value {
			t.Fatalf("ObjectURL(%q) = %q, want the value unchanged", value, got)
		}
	}
}

func TestObjectKeyWithoutConfiguration(t *testing.T) {
	// With no domain configured, a key must not be truncated and a URL must not
	// be silently stripped to something meaningless.
	for _, value := range []string{"public/image/cover.png", "", "https://storage.example.test/public/image/cover.png"} {
		if got := ObjectKey(value); got != value {
			t.Fatalf("ObjectKey(%q) = %q, want the value unchanged", value, got)
		}
	}
}

func TestIsMediaContentType(t *testing.T) {
	for _, media := range []PostContentT{
		ContentTypeImage,
		ContentTypeVideo,
		ContentTypeAudio,
		ContentTypeAttachment,
		ContentTypeChargeAttachment,
	} {
		if !isMediaContentType(media) {
			t.Fatalf("content type %d should be treated as media", media)
		}
	}
	// These rows hold literal content; expanding them would corrupt the text.
	for _, other := range []PostContentT{
		ContentTypeTitle,
		ContentTypeText,
		ContentTypeLink,
		ContentTypeMarkdown,
	} {
		if isMediaContentType(other) {
			t.Fatalf("content type %d must not be treated as media", other)
		}
	}
}
