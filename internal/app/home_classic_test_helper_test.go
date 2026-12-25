package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// openHomeMoreToolsMenu opens the Home page's More tools menu through the
// button a user clicks, scrolling the compact layout when the button is below
// the visible page.
func openHomeMoreToolsMenu(t *testing.T, tt *ui.Tester) {
	t.Helper()
	redraw()
	tt.Frame()
	finishFrames(tt)
	for range 2 {
		button, ok := tt.Find("More tools")
		if !ok {
			t.Fatalf("Home page has no More tools entry: %q", tt.Texts())
		}
		bounds := tt.Image().Bounds()
		if button.X >= 0 && button.Y >= 0 &&
			button.X+button.W <= float32(bounds.Dx()) && button.Y+button.H <= float32(bounds.Dy()) {
			break
		}
		tt.Scroll(ui.Point{X: 8, Y: float32(bounds.Dy()) / 2}, 0, 2000)
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	if err := tt.Click("More tools"); err != nil {
		t.Fatalf("Home page cannot open More tools: %v", err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
}

// openClassicHomeFromMoreTools enters the original Home page through the real
// More tools menu, so classic-only UI assertions keep testing that page.
func openClassicHomeFromMoreTools(t *testing.T, tt *ui.Tester) {
	t.Helper()
	openHomeMoreToolsMenu(t, tt)
	if err := chooseMenuPath(tt, "Classic home"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
}

// openHomeOpenPathForm follows the professional Home page's real entry:
// Open repository, then Open… in the repository manager.
func openHomeOpenPathForm(t *testing.T, tt *ui.Tester) {
	t.Helper()
	redraw()
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("Open repository"); err != nil {
		t.Fatalf("Home page cannot open the repository manager: %v", err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("Open…"); err != nil {
		t.Fatalf("repository manager has no Open… path form: %v", err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
}
