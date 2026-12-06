package mail

import (
	"strings"
	"testing"
)

func TestProjectQuoteImagesFailsClosedOnInlineLimit(t *testing.T) {
	src := `<style>.secret{display:none}</style><img class="secret" src="cid:hidden"><img src="cid:visible">` + strings.Repeat("<br>", 20000)
	got := ProjectQuoteImages(src, map[string]bool{"hidden": true, "visible": true})
	if ids := CIDs(got); len(ids) != 0 {
		t.Fatalf("fallback must suppress all image copying, got %v", ids)
	}
}
