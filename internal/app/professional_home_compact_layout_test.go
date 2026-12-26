package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHomeThreeColumnsAt1024AndResponsiveWidths(t *testing.T) {
	_, tt, _ := recentTester(t, recentRepository{Path: nativePath("/work/repository")})
	for _, width := range []float32{1024, 900, 740, 600} {
		tt.Resize(width, 660)
		redraw()
		tt.Frame()
		finishFrames(tt)
		clone, cloneOK := tt.Find("Clone repository")
		search, searchOK := tt.Find("Search recent folders")
		if !cloneOK || !searchOK {
			t.Fatalf("width %.0f lost home actions or search", width)
		}
		if search.Y != clone.Y || search.X <= clone.X+clone.W || search.X+search.W > width {
			t.Fatalf("width %.0f has misplaced search: action=%+v search=%+v", width, clone, search)
		}
		if width == 1024 {
			if clone != (ui.Rect{X: 50, Y: 95, W: 180, H: 36}) || search != (ui.Rect{X: 280, Y: 95, W: 500, H: 36}) {
				t.Fatalf("1024 home alignment: action=%+v search=%+v", clone, search)
			}
			right, ok := tt.Find("Resources")
			if !ok || right.X != 830 || right.X+right.W > width {
				t.Fatalf("1024 right column = %+v, found=%v", right, ok)
			}
		}
		if width >= 740 {
			right, ok := tt.Find("Resources")
			if !ok || right.X < search.X+search.W || right.X+right.W > width {
				t.Fatalf("width %.0f right column = %+v, found=%v", width, right, ok)
			}
		}
		if all, ok := tt.Find("All"); !ok || all.X+all.W > search.X+search.W+1 {
			t.Fatalf("width %.0f recent tabs overflow the search column: all=%+v search=%+v", width, all, search)
		}
	}
}

func TestProfessionalManagerSidebarTabOrderBothDirections(t *testing.T) {
	for _, size := range [][2]int{{1024, 660}, {1280, 800}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			checkProfessionalManagerTabOrder(t, size[0], size[1])
		})
	}
}

func checkProfessionalManagerTabOrder(t *testing.T, width, height int) {
	tt, a := homeKeyboardHarness(t)
	tt.Resize(float32(width), float32(height))
	homeKeyboardFrames(tt)
	var path []string
	trace := func(action string) {
		name := "<none>"
		for _, node := range tt.AccessAll() {
			if node.Focused {
				name = node.Name
				break
			}
		}
		path = append(path, fmt.Sprintf("%s %q [%s]", action, name, a.focusedRegion()))
	}
	t.Cleanup(func() {
		t.Logf("focus path: %s", strings.Join(path, " -> "))
	})
	dump := func() {
		t.Helper()
		t.Logf("manager=%v modal=%v crash=%v dispatch=%v panes=%v", a.professionalHomeManagerOpen, a.modalOpen(), a.crash != "", buttonSink == a, a.keyboardRects)
		for _, name := range []string{"Close repository manager", "Clone", "Open", "Open…"} {
			node, ok := tt.AccessByRole(ui.RoleButton, name)
			t.Logf("%q present=%v focusable=%v disabled=%v offscreen=%v bounds=%+v", name, ok, node.Focusable, node.Disabled, node.Offscreen, node.UnclippedBounds)
		}
		for i, b := range a.buttons {
			t.Logf("stop %d seq=%d group=%d row=%d bounds=%+v focused=%v", i, b.seq, b.parent, a.rowIndexOf(i), b.rect, b.handle.FocusWithin())
		}
	}
	tab := func(mods ui.Modifiers) {
		tt.Key(mods, ui.KeyTab)
		homeKeyboardFrames(tt)
		if mods == ui.Shift {
			trace("Shift+Tab")
		} else {
			trace("Tab")
		}
	}
	reach := func(want string) {
		t.Helper()
		for i := 0; i < 40 && !tt.Focused(want); i++ {
			tab(0)
		}
		if !tt.Focused(want) {
			dump()
			t.Fatalf("cannot reach %q by Tab", want)
		}
	}
	trace("Home")
	reach("Open repository")
	tt.Key(0, ui.KeyEnter)
	homeKeyboardFrames(tt)
	trace("Enter")
	if !a.professionalHomeManagerOpen {
		t.Fatal("Enter did not open the repository manager")
	}
	reach("Clone")
	step := func(mods ui.Modifiers, want string) {
		t.Helper()
		tab(mods)
		if !tt.Focused(want) {
			dump()
			t.Fatalf("Tab with modifiers %v did not focus %q", mods, want)
		}
	}
	step(ui.Shift, "Close repository manager")
	step(0, "Clone")
	for _, label := range []string{"Open", "Add", "Recent", "Open…", "Favorites", "Groups"} {
		step(0, label)
	}
	for _, label := range []string{"Favorites", "Open…", "Recent", "Add", "Open", "Clone"} {
		step(ui.Shift, label)
	}
	// Exercise a complete wrap via the native status group as well. Starting
	// directly at Clone would miss a cycle from Close back to the status bar.
	reach("Close repository manager")
	step(0, "Clone")
}

func TestProfessionalManagerCompactColumnsAndCloneForm(t *testing.T) {
	(&fakeHost{}).use(t)
	_, tt, _ := recentTester(t)
	tt.Resize(1024, 660)
	redraw()
	tt.Frame()
	if err := tt.Click("Clone repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	first, firstOK := tt.Find("Clone")
	second, secondOK := tt.Find("URL (Git)")
	url, urlOK := tt.Find("Remote repository URL")
	destination, destOK := tt.Find("Local repository path")
	confirm, confirmOK := tt.Find("Clone and open")
	advanced, advancedOK := tt.Find("Advanced clone options")
	if !firstOK || !secondOK || !urlOK || !destOK || !confirmOK || !advancedOK {
		t.Fatalf("clone form lost controls: %q", tt.Texts())
	}
	if first.X != 20 || first.W < 99 || first.W > 100 || second.X != 160 || second.W < 111 || second.W > 112 {
		t.Fatalf("navigation columns: first=%+v second=%+v", first, second)
	}
	if url.X < 312 || url.X > 313 || destination.X != url.X || confirm.X != url.X {
		t.Fatalf("form is not inset from second divider: URL=%+v destination=%+v button=%+v", url, destination, confirm)
	}
	choose, chooseOK := tt.AccessNamed("Choose")
	account, accountOK := tt.AccessNamed("Choose account")
	// recentTester renders a.view without the shell's tab strip. Compare
	// the controls in the full-window coordinates used by the reference.
	if !chooseOK || !accountOK || choose.Bounds.X+choose.Bounds.W != 1004 || account.Bounds.X+account.Bounds.W != 1004 ||
		url.Y+titleBarHeight != 126 || destination.Y+titleBarHeight != 186 || confirm.Y+titleBarHeight != 234 {
		t.Fatalf("1024 clone form bounds: URL=%+v account=%+v destination=%+v choose=%+v confirm=%+v", url, account, destination, choose, confirm)
	}
	if destination.Y-url.Y != 60 || confirm.Y-destination.Y != 48 || advanced.Y-(confirm.Y+confirm.H) != 8 {
		t.Fatalf("form vertical alignment: URL=%+v destination=%+v confirm=%+v advanced=%+v", url, destination, confirm, advanced)
	}
	if !tt.HasText("Repository URL") || !tt.HasText("Local path") || !tt.HasText("OK") {
		t.Fatalf("clone form labels missing: %q", tt.Texts())
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Open…"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	folder, ok := tt.Find("Folder path")
	if !ok || folder.X != url.X {
		t.Fatalf("open form is not aligned with clone form: folder=%+v URL=%+v", folder, url)
	}
}
