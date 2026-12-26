package app

import "testing"

func TestProfessionalDiffControlsStayVisibleAndOperate(t *testing.T) {
	f := newDiffEditFixture(t)
	for _, label := range []string{
		"Edit in diff", "Open file in editor", "Toggle whitespace-only diff changes", "Show whole file",
		"Toggle diff layout", "Toggle diff line wrapping", "Toggle moved-line notes", "Save diff", "File actions", "More diff options",
	} {
		if _, ok := f.tester.Find(label); !ok {
			t.Fatalf("professional diff toolbar missing %q: %q", label, f.texts())
		}
	}
	save, _ := f.tester.Find("Save diff")
	actions, _ := f.tester.Find("File actions")
	expand, _ := f.tester.Find("Maximize panel")
	if save.Y != actions.Y || save.X >= actions.X || expand.X <= actions.X || expand.Y >= actions.Y {
		t.Fatalf("toolbar order: save=%+v actions=%+v expand=%+v", save, actions, expand)
	}
	before := f.app.diffWrap
	if err := f.tester.Click("Toggle diff line wrapping"); err != nil {
		t.Fatalf("toggle wrapping: %v", err)
	}
	f.refresh()
	if f.app.diffWrap == before {
		t.Fatal("wrapping control did not change the diff")
	}
	f.edit(t)
	if f.app.diffEdit.diff == nil {
		t.Fatal("edit control did not open the editable diff")
	}
}
