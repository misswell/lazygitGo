package app

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func professionalWorkspaceTestApp(t *testing.T, files map[string]string) (*harness, string) {
	return professionalWorkspaceTestAppWithDefaults(t, files, false)
}

func professionalWorkspaceTestAppWithDefaults(t *testing.T, files map[string]string, useDefaults bool, initialWidth ...int) (*harness, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		writeCodeTestFile(t, root, name, content)
	}
	h := menuTestApp(t)
	originalList, originalRead, originalRequires := listCodeFiles, readWorkingFile, codeSearchRequiresIndex
	t.Cleanup(func() {
		listCodeFiles, readWorkingFile, codeSearchRequiresIndex = originalList, originalRead, originalRequires
	})
	codeSearchRequiresIndex = false
	listCodeFiles = func(root string) ([]string, error) {
		var paths []string
		err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !entry.Type().IsRegular() {
				return nil
			}
			relative, err := filepath.Rel(root, name)
			if err != nil {
				return err
			}
			paths = append(paths, filepath.ToSlash(relative))
			return nil
		})
		sort.Strings(paths)
		return paths, err
	}
	readWorkingFile = os.ReadFile
	h.app.snapshot.Root = root
	h.app.snapshot.Files = nil
	h.app.snapshotSeq++
	h.app.path = root
	if len(initialWidth) > 0 {
		h.tester.Resize(float32(initialWidth[0]), 660)
	}
	h.app.openParityWorkspace()
	if !useDefaults {
		if h.app.professionalWorkspace.treeOpen {
			h.app.toggleParityDirectory()
		}
		h.app.setProfessionalWorkspaceViewMode(professionalWorkspaceListView)
	}
	h.waitFor(t, "the parity workspace directory", func() bool {
		s := &h.app.professionalWorkspace
		return s.active && s.loaded && !s.loading
	})
	h.refresh()
	return h, root
}

func professionalWorkspaceEntryIndex(entries []professionalWorkspaceEntry, name string) int {
	for index, entry := range entries {
		if entry.Name == name {
			return index
		}
	}
	return -1
}

func professionalWorkspaceRenderedCount(texts []string, entries []professionalWorkspaceEntry) int {
	count := 0
	for _, entry := range entries {
		if slices.Contains(texts, entry.Name) {
			count++
		}
	}
	return count
}

func TestParityWorkspaceReadsRealDirectoryAndOrdersFoldersFirst(t *testing.T) {
	h, root := professionalWorkspaceTestApp(t, map[string]string{
		"alpha/nested.txt": "nested\n",
		"zeta/keep.txt":    "keep\n",
		"beta.txt":         "12345",
		"gamma.txt":        strings.Repeat("g", 64),
		".git/config":      "[core]\n",
		".jj/state":        "state\n",
	})
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	h.app.snapshot.Files = []repository.File{
		{Path: "alpha/nested.txt", Status: "??", Unstaged: true, Added: true},
		{Path: "beta.txt", Status: "M ", Staged: true, Tracked: true},
		{Path: "gamma.txt", Status: "??", Unstaged: true, Added: true},
	}
	h.app.snapshotSeq++
	h.app.refreshProfessionalWorkspace()
	h.waitFor(t, "the refreshed parity workspace", func() bool {
		s := &h.app.professionalWorkspace
		return s.loaded && !s.loading && len(s.entries) == 4
	})
	h.refresh()

	s := &h.app.professionalWorkspace
	var names []string
	byName := make(map[string]professionalWorkspaceEntry, len(s.ordered))
	for _, entry := range s.ordered {
		names = append(names, entry.Name)
		byName[entry.Name] = entry
	}
	want := []string{"alpha", "zeta", "beta.txt", "gamma.txt"}
	if !slices.Equal(names, want) {
		t.Fatalf("workspace order = %v, want folders first then files in name order %v", names, want)
	}
	for _, hidden := range []string{".git", ".jj", "escape"} {
		if _, ok := byName[hidden]; ok {
			t.Fatalf("workspace exposed filtered entry %q", hidden)
		}
	}
	if !byName["alpha"].IsDir || !byName["zeta"].IsDir {
		t.Fatal("directories were not read as directories")
	}
	if byName["beta.txt"].Size != 5 || byName["gamma.txt"].Size != 64 {
		t.Fatalf("real file sizes = beta %d, gamma %d", byName["beta.txt"].Size, byName["gamma.txt"].Size)
	}
	if byName["alpha"].Status != professionalWorkspaceStatusUntracked {
		t.Fatalf("directory status = %v, want untracked from its descendant", byName["alpha"].Status)
	}
	if byName["beta.txt"].Status != professionalWorkspaceStatusModified ||
		byName["gamma.txt"].Status != professionalWorkspaceStatusUntracked {
		t.Fatalf("file statuses = beta %v, gamma %v", byName["beta.txt"].Status, byName["gamma.txt"].Status)
	}
	for _, entry := range s.ordered {
		if entry.Lock != "" {
			t.Fatalf("workspace fabricated lock owner %q for %q", entry.Lock, entry.Name)
		}
	}
	texts := h.texts()
	for _, label := range []string{"Name", "Size", "Locked by", "Status"} {
		if !slices.Contains(texts, label) {
			t.Fatalf("workspace table is missing header %q in %q", label, texts)
		}
	}
}

func TestParityWorkspaceBreadcrumbDoubleClickAndBackToEditor(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{
		"docs/readme.md": "# readme\n",
		"docs/guide.md":  "guide\n",
		"root.txt":       "original\n",
	})
	clickProfessionalButton(t, h.tester, "Editor")
	h.refresh()
	if h.app.professionalWorkspaceShown() {
		t.Fatal("Editor button did not leave the workspace browser")
	}
	h.app.openCodeFile("root.txt", 0)
	doc := waitForCodeDocument(t, h, "root.txt")
	doc.state.Insert("// unsaved\n")
	if !strings.Contains(doc.state.Buffer.String(), "// unsaved") {
		t.Fatal("editor edit was not applied")
	}

	h.app.openParityWorkspace()
	h.waitFor(t, "the workspace browser after editing", func() bool {
		return h.app.professionalWorkspaceShown() && h.app.professionalWorkspace.loaded
	})
	h.refresh()
	doubleClickAt(t, h.tester, "docs")
	h.waitFor(t, "the docs directory", func() bool {
		s := &h.app.professionalWorkspace
		return s.path == "docs" && s.loaded && !s.loading
	})
	h.refresh()
	if _, ok := h.tester.Find("repo"); !ok {
		t.Fatal("root breadcrumb is not visible")
	}
	if _, ok := h.tester.Find("docs"); !ok {
		t.Fatal("current directory breadcrumb is not visible")
	}

	clickProfessionalButton(t, h.tester, "repo")
	h.waitFor(t, "the root directory from the breadcrumb", func() bool {
		s := &h.app.professionalWorkspace
		return s.path == "" && s.loaded && !s.loading
	})
	h.refresh()
	if _, ok := h.tester.Find("root.txt"); !ok {
		t.Fatal("breadcrumb did not return to the root listing")
	}

	clickProfessionalButton(t, h.tester, "Editor")
	h.refresh()
	if h.app.professionalWorkspaceShown() || h.app.activeCodeDocument() != doc {
		t.Fatal("returning to the editor dropped the open document")
	}
	if !strings.Contains(doc.state.Buffer.String(), "// unsaved") {
		t.Fatal("returning to the editor lost unsaved edits")
	}

	h.app.openParityWorkspace()
	h.waitFor(t, "the workspace browser again", func() bool {
		return h.app.professionalWorkspaceShown() && h.app.professionalWorkspace.loaded
	})
	h.refresh()
	doubleClickAt(t, h.tester, "root.txt")
	h.waitFor(t, "the editor opened by double click", func() bool {
		return !h.app.professionalWorkspaceShown() && h.app.activeCodeDocument() == doc
	})
	h.refresh()
	if h.app.code.active != "root.txt" {
		t.Fatalf("active editor file = %q, want root.txt", h.app.code.active)
	}
	if !strings.Contains(doc.state.Buffer.String(), "// unsaved") {
		t.Fatal("opening the file from the workspace reloaded over unsaved edits")
	}
	if h.app.workspaceTab != sectionCode {
		t.Fatalf("workspace tab = %d, want editor section %d", h.app.workspaceTab, sectionCode)
	}
	tab, ok := h.tester.Find("Editor tab root.txt")
	if !ok {
		t.Fatal("the editor tab was not restored")
	}
	if tab.W <= 0 || tab.H <= 0 {
		t.Fatalf("editor tab has empty bounds: %+v", tab)
	}
}

func TestParityWorkspaceSortListGridAndVirtualizedLargeDirectory(t *testing.T) {
	files := map[string]string{
		"alpha/a.txt": "a",
		"zeta/z.txt":  "z",
		"a.txt":       "a",
		"b.txt":       strings.Repeat("b", 2048),
	}
	for index := range 120 {
		files[fmt.Sprintf("file-%03d.txt", index)] = "x"
	}
	h, _ := professionalWorkspaceTestApp(t, files)
	s := &h.app.professionalWorkspace
	if len(s.ordered) != 124 {
		t.Fatalf("ordered entries = %d, want 124", len(s.ordered))
	}
	if s.ordered[0].Name != "alpha" || s.ordered[1].Name != "zeta" || s.ordered[2].Name != "a.txt" {
		t.Fatalf("initial order = %q, %q, %q", s.ordered[0].Name, s.ordered[1].Name, s.ordered[2].Name)
	}
	rendered := professionalWorkspaceRenderedCount(h.texts(), s.ordered)
	if rendered == 0 || rendered >= len(s.ordered) {
		t.Fatalf("list rendered %d of %d entries, want virtualized rows", rendered, len(s.ordered))
	}

	clickProfessionalButton(t, h.tester, "Size")
	h.refresh()
	if s.sort != professionalWorkspaceSortSize || s.descending {
		t.Fatalf("first Size click left sort %v descending=%v", s.sort, s.descending)
	}
	if a, b := professionalWorkspaceEntryIndex(s.ordered, "a.txt"), professionalWorkspaceEntryIndex(s.ordered, "b.txt"); a < 0 || b < 0 || a >= b {
		t.Fatalf("ascending size order has a.txt=%d b.txt=%d", a, b)
	}
	clickProfessionalButton(t, h.tester, "Size")
	h.refresh()
	if !s.descending {
		t.Fatal("second Size click did not reverse the order")
	}
	if a, b := professionalWorkspaceEntryIndex(s.ordered, "a.txt"), professionalWorkspaceEntryIndex(s.ordered, "b.txt"); a < 0 || b < 0 || b >= a {
		t.Fatalf("descending size order has a.txt=%d b.txt=%d", a, b)
	}

	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	if s.viewMode != professionalWorkspaceGridView {
		t.Fatalf("view mode = %v, want grid", s.viewMode)
	}
	gridRendered := professionalWorkspaceRenderedCount(h.texts(), s.ordered)
	if gridRendered == 0 || gridRendered >= len(s.ordered) {
		t.Fatalf("grid rendered %d of %d entries, want virtualized cards", gridRendered, len(s.ordered))
	}

	clickProfessionalButton(t, h.tester, "List view")
	h.refresh()
	if s.viewMode != professionalWorkspaceListView {
		t.Fatalf("view mode = %v, want list", s.viewMode)
	}
}

func TestParityWorkspaceDirectoryDrawerToggle(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{
		"alpha/nested/leaf.txt": "leaf\n",
		"alpha/top.txt":         "top\n",
		"zeta/z.txt":            "z\n",
		"root.txt":              "root\n",
	})
	clickProfessionalButton(t, h.tester, "Show directory tree")
	h.refresh()
	h.waitFor(t, "the workspace directory tree", func() bool {
		s := &h.app.professionalWorkspace
		return s.treeOpen && len(s.tree.rows) >= 3 && !s.tree.loading[""]
	})
	if _, ok := h.tester.Find("Directory tree"); !ok {
		t.Fatal("directory tree drawer did not render")
	}
	clickProfessionalButton(t, h.tester, "Open or close")
	h.refresh()
	h.waitFor(t, "the expanded alpha directory", func() bool {
		s := &h.app.professionalWorkspace
		return s.tree.expanded["alpha"] && len(s.tree.children["alpha"]) > 0 ||
			s.tree.expanded["zeta"] && len(s.tree.children["zeta"]) > 0
	})
	clickProfessionalButton(t, h.tester, "Hide directory tree")
	h.refresh()
	if h.app.professionalWorkspace.treeOpen {
		t.Fatal("Hide directory tree did not close the drawer")
	}

	h.app.setWorkspaceTab(sectionChanges)
	h.refresh()
	h.app.toggleParityDirectory()
	h.refresh()
	if h.app.workspaceTab != sectionChanges || !h.app.professionalWorkspace.treeOpen {
		t.Fatalf("toggleParityDirectory left tab %d treeOpen=%v", h.app.workspaceTab, h.app.professionalWorkspace.treeOpen)
	}
	h.app.toggleParityDirectory()
	h.refresh()
	if h.app.professionalWorkspace.treeOpen {
		t.Fatal("second toggleParityDirectory did not close the drawer")
	}
}

func TestParityWorkspaceAsyncDropsStaleSessionGenerationPath(t *testing.T) {
	for _, test := range []struct {
		name         string
		navigateBeta bool
		mutate       func(*app)
	}{
		{name: "path", navigateBeta: true, mutate: func(*app) {}},
		{name: "generation", mutate: func(a *app) { a.generation++ }},
		{name: "session", mutate: func(a *app) { a.session = fakeSession{} }},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, _ := professionalWorkspaceTestApp(t, map[string]string{
				"alpha/a.txt": "a\n",
				"beta/b.txt":  "b\n",
			})
			originalUpdate := h.app.updateChanged
			originalReader := professionalWorkspaceReadDir
			t.Cleanup(func() {
				h.app.updateChanged = originalUpdate
				professionalWorkspaceReadDir = originalReader
			})
			publications := make(chan func() bool, 4)
			h.app.updateChanged = func(fn func() bool) { publications <- fn }
			started := make(chan struct{})
			release := make(chan struct{})
			var startOnce sync.Once
			professionalWorkspaceReadDir = func(ctx context.Context, client remoteWorkspaceClient, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
				if relative == "alpha" {
					startOnce.Do(func() { close(started) })
					<-release
					return professionalWorkspaceDirResult{Entries: []professionalWorkspaceEntry{{
						Name: "stale-only.txt", Path: "alpha/stale-only.txt", Size: 1,
					}}}, nil
				}
				return readProfessionalWorkspaceDir(ctx, client, root, relative, limit)
			}

			h.app.navigateProfessionalWorkspace("alpha")
			<-started
			if test.navigateBeta {
				h.app.navigateProfessionalWorkspace("beta")
				betaPublish := <-publications
				if !betaPublish() {
					t.Fatal("the current beta directory result was rejected")
				}
			}
			test.mutate(h.app)
			close(release)
			stalePublish := <-publications
			if stalePublish() {
				t.Fatal("a stale directory result was accepted")
			}
			s := &h.app.professionalWorkspace
			if test.navigateBeta {
				if s.path != "beta" || len(s.entries) != 1 || s.entries[0].Name != "b.txt" {
					t.Fatalf("after stale path publication: path=%q entries=%+v", s.path, s.entries)
				}
				return
			}
			if s.path != "alpha" || s.loaded || !s.loading || len(s.entries) != 0 {
				t.Fatalf("after stale %s publication: path=%q loaded=%v loading=%v entries=%+v",
					test.name, s.path, s.loaded, s.loading, s.entries)
			}
		})
	}
}

type parityJJSession struct{ fakeSession }

func (parityJJSession) JJ() bool { return true }

func TestParityWorkspaceModesAndStartup(t *testing.T) {
	h := menuTestApp(t)
	originalSession := h.app.session
	t.Cleanup(func() { h.app.session = originalSession })
	if !h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("default Git startup did not allow the workspace browser")
	}

	h.app.settings.StartSection = "code"
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("explicit Code start page was overridden")
	}
	h.app.settings.StartSection = ""
	h.app.settings.OpenRepositoriesOnOverview = true
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("Overview start page was overridden")
	}
	h.app.settings.OpenRepositoriesOnOverview = false

	h.app.startFileOnce = "one.txt"
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("startup file open was overridden")
	}
	h.app.startFileOnce = ""
	h.app.code.active = "one.txt"
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("an already opened editor file was overridden")
	}
	h.app.code.active = ""

	h.app.resume = workspaceResume{
		workspacePosition: workspacePosition{Section: "code", Code: "one.txt"},
		active:            true,
	}
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("a restored editor workspace was overridden")
	}
	h.app.resume = workspaceResume{}

	h.app.state = stateLoading
	h.app.openingPreview = &openingWorkspace{choice: sectionCode + 1}
	if h.app.professionalWorkspaceStartupAllowsBrowser() {
		t.Fatal("an explicit opening-page choice was overridden")
	}
	h.app.openParityWorkspace()
	if h.app.professionalWorkspace.pending {
		t.Fatal("an explicit opening-page choice became a pending workspace launch")
	}
	h.app.openingPreview.choice = 0
	h.app.professionalWorkspace.pending = false
	h.app.openParityWorkspace()
	if !h.app.professionalWorkspace.pending || h.app.openingPreview.choice != sectionCode+1 {
		t.Fatalf("default startup pending=%v choice=%d", h.app.professionalWorkspace.pending, h.app.openingPreview.choice)
	}
	h.app.state = stateReady
	h.app.openingPreview = nil
	h.app.professionalWorkspace.pending = false

	baseSession, ok := originalSession.(fakeSession)
	if !ok {
		t.Fatalf("unexpected fixture session %T", originalSession)
	}
	h.app.workspaceTab = sectionChanges
	h.app.session = parityJJSession{fakeSession: baseSession}
	h.app.openParityWorkspace()
	if h.app.professionalWorkspace.active || h.app.workspaceTab != sectionChanges {
		t.Fatalf("jj workspace was changed: active=%v tab=%d", h.app.professionalWorkspace.active, h.app.workspaceTab)
	}
	h.app.session = nil
	h.app.openParityWorkspace()
	if h.app.professionalWorkspace.active || h.app.workspaceTab != sectionChanges {
		t.Fatalf("plain folder was changed: active=%v tab=%d", h.app.professionalWorkspace.active, h.app.workspaceTab)
	}
}

func TestParityWorkspacePendingStartupLoadsOnFirstView(t *testing.T) {
	h := menuTestApp(t)
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	writeCodeTestFile(t, root, "alpha.txt", "alpha\n")
	h.app.snapshot.Root = root
	h.app.snapshot.Files = nil
	h.app.snapshotSeq++
	h.app.path = root
	h.app.state = stateLoading
	h.app.openingPreview = &openingWorkspace{root: root}
	h.app.openParityWorkspace()
	if !h.app.professionalWorkspace.pending {
		t.Fatal("startup did not record a pending workspace browser")
	}

	h.app.state = stateReady
	h.app.openingPreview = nil
	h.app.workspaceTab = sectionCode
	h.refresh()
	h.waitFor(t, "the startup workspace directory", func() bool {
		s := &h.app.professionalWorkspace
		return s.active && s.loaded && !s.loading && len(s.entries) == 1
	})
	h.refresh()
	if h.app.professionalWorkspace.entries[0].Name != "alpha.txt" {
		t.Fatalf("startup workspace entry = %+v", h.app.professionalWorkspace.entries[0])
	}
}

func TestParityWorkspaceLayoutMatchesUGitGeometry(t *testing.T) {
	h, _ := professionalWorkspaceTestApp(t, map[string]string{
		"alpha/one.txt": "a",
		"beta.txt":      "bb",
		"gamma.txt":     "ggg",
	})
	treeButton := professionalButtonBounds(t, h.tester, "Show directory tree")
	gridButton := professionalButtonBounds(t, h.tester, "Grid view")
	listButton := professionalButtonBounds(t, h.tester, "List view")
	editorButton := professionalButtonBounds(t, h.tester, "Editor")
	if treeButton.H != 30 || gridButton.W != 40 || gridButton.H != 30 || listButton.W != 40 || listButton.H != 30 {
		t.Fatalf("path bar controls = tree %+v grid %+v list %+v editor %+v", treeButton, gridButton, listButton, editorButton)
	}
	if editorButton.X <= treeButton.X || gridButton.X <= editorButton.X || listButton.X <= gridButton.X {
		t.Fatalf("path bar controls are not left-to-right: tree=%v grid=%v list=%v editor=%v",
			treeButton.X, gridButton.X, listButton.X, editorButton.X)
	}
	if editorButton.X+editorButton.W > 1280-20+1 {
		t.Fatalf("editor control exceeds right padding: %+v", editorButton)
	}
	if treeButton.X < 60 || treeButton.X > 80 {
		t.Fatalf("tree-closed content starts at x=%.1f, want about 69 after the 49 rail and 20 padding", treeButton.X)
	}

	nameHeader := professionalButtonBounds(t, h.tester, "Name")
	sizeHeader := professionalButtonBounds(t, h.tester, "Size")
	statusHeader := professionalButtonBounds(t, h.tester, "Status")
	lockHeader, ok := h.tester.Find("Locked by")
	if !ok {
		t.Fatal("Locked by header is not visible")
	}
	if nameHeader.H != 30 || sizeHeader.H != 30 || statusHeader.H != 30 {
		t.Fatalf("table header heights = name %v size %v status %v", nameHeader.H, sizeHeader.H, statusHeader.H)
	}
	if !(nameHeader.X < sizeHeader.X && sizeHeader.X < lockHeader.X && lockHeader.X < statusHeader.X) {
		t.Fatalf("table columns out of order: name=%v size=%v locked=%v status=%v",
			nameHeader.X, sizeHeader.X, lockHeader.X, statusHeader.X)
	}
	if statusHeader.X+statusHeader.W > 1280-20+1 {
		t.Fatalf("status column exceeds right padding: %+v", statusHeader)
	}

	alpha, alphaOK := h.tester.Find("alpha")
	beta, betaOK := h.tester.Find("beta.txt")
	if !alphaOK || !betaOK {
		t.Fatal("workspace rows are not visible for layout measurement")
	}
	if delta := beta.Y - alpha.Y; delta < 29 || delta > 31 {
		t.Fatalf("row pitch = %.1f, want 30", delta)
	}
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "parity-workspace-list", h.tester)
	}

	clickProfessionalButton(t, h.tester, "Show directory tree")
	h.refresh()
	h.waitFor(t, "the layout directory tree", func() bool {
		s := &h.app.professionalWorkspace
		return s.treeOpen && len(s.tree.rows) >= 2 && !s.tree.loading[""]
	})
	shifted := professionalButtonBounds(t, h.tester, "Hide directory tree")
	if delta := shifted.X - treeButton.X; delta < 199 || delta > 201 {
		t.Fatalf("directory tree shifted content by %.1f, want about 200", delta)
	}
	if dir := os.Getenv("MYGO_SHOTS"); dir != "" {
		saveScreenshot(t, dir, "parity-workspace-tree", h.tester)
	}
}
