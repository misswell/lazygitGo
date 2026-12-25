package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHistoryRowsShowAuthorAvatars(t *testing.T) {
	h, _ := historyHarness(t)
	h.waitFor(t, "the commit detail files", func() bool {
		return !h.app.historyFilter.loading && len(h.app.commitFiles) > 0 && !h.app.commitFilesLoading
	})
	h.refresh()
	// The fixture's commits are Ada's, so every row's avatar holds an A.
	if !containsText(h.texts(), "A") {
		t.Fatalf("History rows show no author initial: %q", h.texts())
	}
	// The detail pane lays out the author's name and address beside their
	// avatar, on the same row, rather than keeping them only in a tooltip.
	detail, ok := h.tester.Find("Commit files")
	if !ok {
		t.Fatalf("the commit detail file list is missing: %q", h.texts())
	}
	author, ok := h.tester.Find("Ada <ada@example.com>")
	if !ok {
		t.Fatalf("the commit detail misses the author line: %q", h.texts())
	}
	if author.W <= 0 || author.H <= 0 {
		t.Fatalf("the author line has no laid out size: %+v", author)
	}
	if author.X < detail.X || author.X+author.W > 1280 {
		t.Fatalf("the author line %+v escapes the right-hand detail pane at %v", author, detail)
	}
	var avatar ui.Rect
	foundAvatar := false
	for _, node := range h.tester.AccessAll() {
		if node.Name == authorLabel("Ada", "ada@example.com") && node.Bounds.W > 0 &&
			node.Bounds.X >= detail.X-24 && node.Bounds.Y < detail.Y {
			avatar, foundAvatar = node.Bounds, true
			break
		}
	}
	if !foundAvatar {
		t.Fatalf("the detail pane shows no avatar beside the author line: %q", h.texts())
	}
	if author.X < avatar.X+avatar.W {
		t.Fatalf("the author line %+v is not to the right of the avatar %+v", author, avatar)
	}
	if author.Y+author.H <= avatar.Y || author.Y >= avatar.Y+avatar.H {
		t.Fatalf("the author line %+v is not on the avatar's row %+v", author, avatar)
	}
	info, ok := h.tester.AccessNamed("Ada <ada@example.com>")
	if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("assistive technology cannot read the author line: %+v found=%v", info, ok)
	}
}

// The author picture follows its setting as it is changed, without the page
// being rebuilt.
func TestAuthorAvatarFollowsItsSettingAtOnce(t *testing.T) {
	h, _ := historyHarness(t)
	label := authorLabel("Ada", "ada@example.com")
	before, ok := h.tester.Find(label)
	if !ok {
		t.Fatalf("no author avatar in the history rows: %q", h.texts())
	}
	h.app.settings.AvatarSize = 18
	h.app.settingsChanged()
	h.refresh()
	h.tester.Frame()
	after, ok := h.tester.Find(label)
	if !ok {
		t.Fatal("the avatar went away when its size changed")
	}
	if after.W >= before.W-4 || after.W < 17 || after.W > 19 {
		t.Fatalf("avatar width %v -> %v, want it to shrink to 18", before.W, after.W)
	}
}
