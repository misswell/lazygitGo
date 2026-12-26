package app

import (
	"runtime"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryQuickBarKeepsFiltersAtReferenceWidth(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot = repository.Snapshot{
		Branch: "main", Branches: []repository.Branch{{Name: "main", Head: true}},
		Commits: []repository.Commit{{Hash: "abc", Subject: "Initial", AuthorName: "Ada"}},
	}
	a.historyFilter.applied = repository.CommitFilter{Branch: "main"}
	a.historyFilter.draft = a.historyFilter.applied
	a.historyFilter.defaulted = true
	tt := ui.NewTester(a.professionalHistoryQuickBar, 500, 120)
	t.Cleanup(tt.Close)
	for range 4 {
		tt.Frame()
	}
	for _, label := range []string{"Search commits", "User", "Date", "Highlight commit", "Sort", "More history actions"} {
		info, ok := tt.AccessNamed(tr(label))
		if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.X+info.Bounds.W > 500.5 {
			t.Fatalf("history control %q is not accessible at 500 DIP: %+v", label, info)
		}
	}
	if err := tt.Click(tr("Search commits")); err != nil {
		t.Fatalf("focus history search: %v", err)
	}
	tt.Type("Initial")
	tt.Frame()
	if err := tt.Click(tr("User")); err != nil {
		t.Fatalf("open author filter after searching: %v", err)
	}
	tt.Frame()
	if !tt.HasText(tr("Any author")) {
		t.Fatalf("author filter did not open: %q", tt.Texts())
	}
}

func TestProfessionalDiffEncodingSharesFileTitleRow(t *testing.T) {
	f := newDiffEditFixture(t)
	deadline := time.Now().Add(5 * time.Second)
	for !f.tester.HasText("UTF-8") && time.Now().Before(deadline) {
		runtime.Gosched()
		f.tester.Frame()
	}
	encoding, ok := f.tester.Find("UTF-8")
	if !ok {
		t.Fatalf("verified encoding is missing: %q", f.texts())
	}
	title, ok := f.tester.Find("Diff tab notes.txt")
	if !ok || encoding.Y >= title.Y+title.H || title.Y >= encoding.Y+encoding.H {
		t.Fatalf("encoding does not share the file title row: title=%+v encoding=%+v", title, encoding)
	}
	if !f.app.diffSplit {
		t.Fatal("fixture did not start with a split diff")
	}
	if err := f.tester.Click("Toggle diff layout"); err != nil {
		t.Fatalf("switch to unified diff: %v", err)
	}
	f.refresh()
	if !f.tester.HasText("UTF-8") {
		t.Fatal("switching layouts removed the file encoding")
	}
	if f.tester.HasText(tr("Base version")+" LF") || f.tester.HasText(tr("Local changes")+" LF") {
		t.Fatal("split side headings remained in the unified diff")
	}
}
