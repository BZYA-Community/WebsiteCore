package textcontent

import "testing"

func TestIllustrationMarkers(t *testing.T) {
	allowed := func(slot int) bool { return slot == 1 || slot == 13 }
	if got := WithoutIllustrations("![封面](#asset-1)正文![](#asset-13)", allowed); got != "正文" {
		t.Errorf("unexpected text %q", got)
	}
	if got := WithoutIllustrations("![封面](#asset-7)正文", nil); got != "正文" {
		t.Errorf("unexpected summary %q", got)
	}
	for _, s := range []string{"![缺图](#asset-2)", "![无效](#asset-0)", "![外链](https://example.org/file.jpg)", "![大小写](#ASSET-1)", "![不完整](#asset-1", "![x <img src=x>](#asset-1)", "![![nested](#asset-2)](#asset-1)"} {
		if got := WithoutIllustrations(s, allowed); got != s {
			t.Errorf("changed unknown reference %q", got)
		}
	}
}
