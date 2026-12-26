package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalHomeCompactEntriesAndRecentViews(t *testing.T) {
	(&fakeHost{}).use(t)
	pinned := nativePath("/work/pinned")
	worktree := nativePath("/work/feature")
	repo := nativePath("/work/repository")
	folder := nativePath("/work/notes")
	a, tt, _ := recentTester(t,
		recentRepository{Path: pinned, Pinned: true},
		recentRepository{Path: worktree, Worktree: true},
		recentRepository{Path: repo},
		recentRepository{Path: folder, EditorOnly: true},
	)
	a.openWorkbenchTab = func() {}
	redraw()
	tt.Frame()

	clone, cloneOK := tt.Find("Clone repository")
	open, openOK := tt.Find("Open repository")
	newRepo, newOK := tt.Find("New repository")
	if !cloneOK || !openOK || !newOK ||
		clone != (ui.Rect{X: 50, Y: 95, W: 180, H: 36}) ||
		open != (ui.Rect{X: 50, Y: 151, W: 180, H: 36}) ||
		newRepo != (ui.Rect{X: 50, Y: 207, W: 180, H: 36}) {
		t.Fatalf("home actions are not the vertical 180×36 buttons at x=50 y=95,151,207: clone=%+v open=%+v new=%+v", clone, open, newRepo)
	}
	if _, found := tt.Find("Search recent folders"); !found {
		t.Error("Home lost the recent folder search")
	}
	recent, recentOK := tt.Find("Recent")
	favorites, favoritesOK := tt.Find("Favorites")
	all, allOK := tt.Find("All")
	if !recentOK || !favoritesOK || !allOK ||
		!(recent.X < favorites.X && favorites.X < all.X) {
		t.Fatalf("home tabs are not ordered Recent, Favorites, All: %+v %+v %+v", recent, favorites, all)
	}

	if err := tt.Click("More tools"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	for _, label := range []string{"Workbench", "SSH or Docker"} {
		if _, found := tt.AccessNamed(label); !found {
			t.Errorf("More tools is missing %q", label)
		}
	}
	tt.Key(0, ui.KeyEscape)
	redraw()
	tt.Frame()

	if err := tt.Click("Open repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	recent, recentOK = tt.Find("Recent")
	openMore, openMoreOK := tt.Find("Open…")
	favorites, favoritesOK = tt.Find("Favorites")
	groups, groupsOK := tt.Find("Groups")
	if !recentOK || !openMoreOK || !favoritesOK || !groupsOK ||
		!(recent.Y < openMore.Y && openMore.Y < favorites.Y && favorites.Y < groups.Y) {
		t.Fatalf("repository manager navigation is not ordered Recent, Open…, Favorites, Groups: %+v %+v %+v %+v",
			recent, openMore, favorites, groups)
	}

	if err := tt.Click("Open…"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	for _, label := range []string{"Folder path", "Browse folder"} {
		if _, found := tt.Find(label); !found {
			t.Errorf("Open… is missing the existing control %q", label)
		}
	}

	if err := tt.Click("Favorites"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !tt.HasText("Favorite repositories") || !tt.HasText(pinned) || tt.HasText(repo) || tt.HasText(folder) {
		t.Fatalf("Favorites did not show only pinned entries: %q", tt.Texts())
	}

	if err := tt.Click("Groups"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	for _, group := range []string{"Pinned", "Worktrees", "Repositories", "Editor folders"} {
		if _, found := tt.Find(group); !found {
			t.Errorf("grouped view is missing %q: %q", group, tt.Texts())
		}
	}
	first, firstOK := tt.Find("Open " + pinned)
	second, secondOK := tt.Find("Open " + worktree)
	third, thirdOK := tt.Find("Open " + repo)
	fourth, fourthOK := tt.Find("Open " + folder)
	if !firstOK || !secondOK || !thirdOK || !fourthOK ||
		!(first.Y < second.Y && second.Y < third.Y && third.Y < fourth.Y) {
		t.Fatalf("grouped rows are out of order: %+v %+v %+v %+v", first, second, third, fourth)
	}

	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if _, found := tt.Find("New local repository"); !found {
		t.Fatal("New repository did not open the local creation panel")
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if tt.HasText("New local repository") {
		t.Fatalf("Open repository did not leave the creation panel: texts=%q", tt.Texts())
	}
	if err := tt.Click("Open…"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if tt.HasText("New local repository") || !tt.Focused("Folder path") {
		t.Fatalf("Open… did not return to the path field: texts=%q", tt.Texts())
	}

	if err := tt.Click("Clone"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !tt.HasText("github.com") {
		t.Fatal("GitHub hosting entry is missing")
	}
	if err := tt.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if _, found := tt.Find("Remote repository URL"); !found {
		t.Fatal("clone form lost the accessible URL label")
	}
	if !a.cloneOpen || !tt.HasText("Repository URL") {
		t.Fatalf("Clone entry did not open the URL/account clone form: open=%v texts=%q", a.cloneOpen, tt.Texts())
	}
	if _, found := tt.Find("Choose account"); !found {
		t.Fatal("clone form lost its account repository chooser")
	}
	tt.Key(0, ui.KeyEscape)
	redraw()
	tt.Frame()
}

func TestProfessionalHomeRecentClickSelectsAndDoubleClickOrEnterOpens(t *testing.T) {
	newHome := func(t *testing.T, first, second string) (*app, *ui.Tester, *updates, *recordedOpener) {
		t.Helper()
		opener := &recordedOpener{snapshot: repository.Snapshot{Root: second, Branch: "main"}}
		a := newApp(opener)
		a.state = stateEmpty
		a.recentRepositories = []recentRepository{
			{Path: first, LastOpened: timeNow()},
			{Path: second, LastOpened: timeNow() - 10},
		}
		updates := newUpdates()
		a.update = updates.update
		tt := ui.NewTester(a.view, 1280, 800)
		t.Cleanup(tt.Close)
		redraw()
		tt.Frame()
		return a, tt, updates, opener
	}
	selectRow := func(t *testing.T, a *app, tt *ui.Tester, second string) string {
		t.Helper()
		row := "Open " + second
		if err := tt.Click(row); err != nil {
			t.Fatal(err)
		}
		redraw()
		tt.Frame()
		if a.state != stateEmpty || a.selectedRecent != 1 {
			t.Fatalf("single click should select without opening: state=%v selected=%d", a.state, a.selectedRecent)
		}
		return row
	}

	t.Run("double click", func(t *testing.T) {
		first := nativePath("/work/first")
		second := nativePath("/work/second")
		a, tt, updates, opener := newHome(t, first, second)
		row := selectRow(t, a, tt, second)
		doubleClickAt(t, tt, row)
		waitForProfessionalPickerOpen(t, a, tt, updates)
		if len(opener.opened) != 1 || opener.opened[0] != second {
			t.Fatalf("double click opened %v, want %s", opener.opened, second)
		}
	})

	t.Run("enter", func(t *testing.T) {
		first := nativePath("/work/first")
		second := nativePath("/work/second")
		a, tt, updates, opener := newHome(t, first, second)
		selectRow(t, a, tt, second)
		tt.Key(0, ui.KeyEnter)
		waitForProfessionalPickerOpen(t, a, tt, updates)
		if len(opener.opened) != 1 || opener.opened[0] != second {
			t.Fatalf("Enter opened %v, want %s", opener.opened, second)
		}
	})
}

func TestProfessionalHomeNewRepositoryCreatesInitializesAndOpens(t *testing.T) {
	root := filepath.Join(t.TempDir(), "new-repository")
	opener := &recordedOpener{
		notRepository: true,
		snapshot:      repository.Snapshot{Root: root, Branch: "main"},
	}
	a := newApp(opener)
	a.state = stateEmpty
	updates := newUpdates()
	a.update = updates.update
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	redraw()
	tt.Frame()

	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(root)
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	if a.state != stateLoading {
		t.Fatalf("Create repository did not start creating %q: state=%v err=%q", root, a.state, a.errMessage)
	}
	for step := 0; step < 20 && a.state != stateReady; step++ {
		if a.state == stateError {
			t.Fatalf("new repository failed: %q", a.errMessage)
		}
		updates.waitForUpdate(t)
		redraw()
		tt.Frame()
	}
	if a.state != stateReady {
		t.Fatalf("new repository did not open: state=%v err=%q", a.state, a.errMessage)
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		t.Fatalf("new repository folder was not created: info=%v err=%v", info, err)
	}
	wantRoot := cleanRepoPath(root)
	if len(opener.inited) != 1 || opener.inited[0] != wantRoot {
		t.Fatalf("initialized repositories = %v, want [%s]", opener.inited, wantRoot)
	}
	if a.snapshot.Root != root {
		t.Fatalf("opened root = %q, want %q", a.snapshot.Root, root)
	}
}

func TestProfessionalHomeNewRepositoryValidatesPath(t *testing.T) {
	a, tt, _ := recentTester(t)
	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !tt.HasText("Enter a local folder for the new repository.") {
		t.Fatalf("empty path was not rejected: %q", tt.Texts())
	}

	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ssh://example.com/owner/repository")
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !tt.HasText("Remote addresses cannot be used for a new local repository.") {
		t.Fatalf("remote path was not rejected: %q", tt.Texts())
	}
	if a.state != stateEmpty {
		t.Fatalf("validation changed state to %v", a.state)
	}
}

func TestProfessionalHomeNewRepositoryOpensExistingGitWithoutReinitializing(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	opener := &recordedOpener{snapshot: repository.Snapshot{Root: root, Branch: "main"}}
	a := newApp(opener)
	a.state = stateEmpty
	updates := newUpdates()
	a.update = updates.update
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	redraw()
	tt.Frame()

	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(root)
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	for step := 0; step < 12 && a.state != stateReady; step++ {
		if a.state == stateError {
			t.Fatalf("existing repository failed to open: %q", a.errMessage)
		}
		updates.waitForUpdate(t)
		redraw()
		tt.Frame()
	}
	if a.state != stateReady {
		t.Fatalf("existing repository did not open: state=%v err=%q", a.state, a.errMessage)
	}
	if len(opener.inited) != 0 {
		t.Fatalf("existing Git repository was initialized again: %v", opener.inited)
	}
}

func waitForProfessionalPickerOpen(t *testing.T, a *app, tt *ui.Tester, updates *updates) {
	t.Helper()
	for range 12 {
		if a.state == stateReady && len(updates.done) == 0 {
			return
		}
		updates.waitForUpdate(t)
		redraw()
		tt.Frame()
	}
	if a.state != stateReady {
		t.Fatalf("repository did not open: state=%v err=%q", a.state, a.errMessage)
	}
}
