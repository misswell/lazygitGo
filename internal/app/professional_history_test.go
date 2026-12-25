package app

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func clickHistoryToolbarButton(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	for _, info := range tester.AccessAll() {
		if info.Name != label || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		switch info.Role {
		case ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton:
			tester.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
			tester.Frame()
			return
		}
	}
	t.Fatalf("history toolbar button %q is missing: %q", label, tester.Texts())
}

func openHistoryMoreMenu(t *testing.T, h *harness) {
	t.Helper()
	clickHistoryToolbarButton(t, h.tester, tr("More history actions"))
	h.tester.Frame()
}

func chooseHistoryMoreAction(t *testing.T, h *harness, label string) {
	t.Helper()
	openHistoryMoreMenu(t, h)
	h.chooseMenuItem(t, label)
}

func historyLeftPaneButtonBounds(tester *ui.Tester, label string, left, right float32) (ui.Rect, bool) {
	for _, info := range tester.AccessAll() {
		if info.Name != label || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		switch info.Role {
		case ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton:
		default:
			continue
		}
		if info.Bounds.X < left || info.Bounds.X+info.Bounds.W > right {
			continue
		}
		return info.Bounds, true
	}
	return ui.Rect{}, false
}

func historyPaneDividerBounds(t *testing.T, tester *ui.Tester) ui.Rect {
	t.Helper()
	more, ok := tester.AccessNamed(tr("More history actions"))
	if !ok || more.Offscreen || more.Bounds.W <= 0 || more.Bounds.H <= 0 {
		t.Fatalf("History toolbar More action is missing: %q", tester.Texts())
	}
	var toolbar ui.Rect
	toolbarFound := false
	for _, info := range tester.AccessAll() {
		if info.Role != ui.RoleToolbar || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		if more.Bounds.X < info.Bounds.X-0.5 ||
			more.Bounds.X+more.Bounds.W > info.Bounds.X+info.Bounds.W+0.5 {
			continue
		}
		if !toolbarFound || info.Bounds.W < toolbar.W {
			toolbar, toolbarFound = info.Bounds, true
		}
	}
	if !toolbarFound {
		t.Fatalf("History toolbar is missing around its More action: %q", tester.Texts())
	}
	var divider ui.Rect
	dividerFound := false
	var dividerCenter float32
	for _, info := range tester.AccessAll() {
		if info.Name != tr("Drag to resize") || info.Offscreen ||
			info.Bounds.W <= 0 || info.Bounds.W > 16 || info.Bounds.H < 200 {
			continue
		}
		center := info.Bounds.X + info.Bounds.W/2
		if center < toolbar.X+toolbar.W {
			continue
		}
		if !dividerFound || center < dividerCenter {
			divider, dividerCenter, dividerFound = info.Bounds, center, true
		}
	}
	if !dividerFound {
		t.Fatal("History list has no draggable divider")
	}
	return divider
}

func TestProfessionalHistoryBranchScopeControls(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the initial history", func() bool { return !h.app.historyFilter.loading })
	h.refresh()

	for _, want := range []string{"Search commits", "User", "Date", "Highlight commit", "Sort", "More history actions"} {
		if _, ok := h.tester.AccessNamed(want); !ok {
			t.Fatalf("the history toolbar is missing %q: %q", want, h.texts())
		}
	}
	if got := h.app.historyFilter.applied.Branch; got != "main" || !h.app.historyFilter.defaulted {
		t.Fatalf("history did not open on the checked-out branch: %+v", h.app.historyFilter)
	}

	current := branchFilterLabel(h.app.snapshot.Branches, h.app.historyFilter.applied.Branch)
	clickHistoryToolbarButton(t, h.tester, current)
	h.refresh()
	h.requireMenuLabels(t, "Current", "All branches", "feature", "More branches…")
	h.chooseMenuItem(t, "All branches")
	h.waitFor(t, "the all-branch history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Branch == ""
	})
	if got := h.app.historyFilter.applied.Branch; got != "" || h.app.historyFilter.defaulted {
		t.Fatalf("all-branches scope = %+v", h.app.historyFilter)
	}

	clickHistoryToolbarButton(t, h.tester, branchFilterLabel(h.app.snapshot.Branches, ""))
	h.refresh()
	h.requireMenuLabels(t, "Current", "All branches", "feature", "More branches…")
	h.chooseMenuItem(t, "feature")
	h.waitFor(t, "the feature-branch history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Branch == "feature"
	})
	if h.app.historyFilter.defaulted {
		t.Fatal("a specific branch was treated as the checkout default")
	}
	calls.mu.Lock()
	last := calls.searches[len(calls.searches)-1]
	calls.mu.Unlock()
	if last.Branch != "feature" {
		t.Fatalf("branch choice sent %+v, want feature", last)
	}

	clickHistoryToolbarButton(t, h.tester, branchFilterLabel(h.app.snapshot.Branches, "feature"))
	h.refresh()
	h.chooseMenuItem(t, "Current")
	h.waitFor(t, "the current branch history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Branch == "main"
	})
	if !h.app.historyFilter.defaulted {
		t.Fatal("Current did not restore the checkout-following default")
	}
}

func TestProfessionalHistoryQuickSearchAuthorAndDate(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the initial history", func() bool { return !h.app.historyFilter.loading })
	h.refresh()

	if err := h.tester.Click("Search commits"); err != nil {
		t.Fatalf("focus the quick search: %v", err)
	}
	h.tester.Type("Initial")
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	h.settle(t)
	h.waitFor(t, "the message-filtered history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Query == "Initial"
	})
	h.refresh()
	if !slices.Contains(h.texts(), "Initial commit") || slices.Contains(h.texts(), "Second commit") {
		t.Fatalf("quick search did not narrow the list: %q", h.texts())
	}

	clickHistoryToolbarButton(t, h.tester, "User")
	h.refresh()
	h.requireMenuLabels(t, "Any author", "Ada", "More authors…")
	h.chooseMenuItem(t, "Ada")
	h.waitFor(t, "the author-filtered history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Author == "Ada"
	})
	if got := h.app.historyFilter.applied.Query; got != "Initial" {
		t.Fatalf("choosing an author dropped the search: %q", got)
	}

	clickHistoryToolbarButton(t, h.tester, "Date")
	h.refresh()
	h.requireMenuLabels(t, "Any date", "Last 7 days", "Last 30 days", "Last 90 days", "Last 1 year", "Custom range…")
	h.chooseMenuItem(t, "Last 30 days")
	h.waitFor(t, "the date-filtered history", func() bool {
		return !h.app.historyFilter.loading && !h.app.historyFilter.applied.Since.IsZero()
	})
	applied := h.app.historyFilter.applied
	if applied.Author != "Ada" || applied.Query != "Initial" {
		t.Fatalf("date preset dropped earlier filters: %+v", applied)
	}
	if span := applied.Until.Sub(applied.Since); span < 29*24*time.Hour || span > 31*24*time.Hour {
		t.Fatalf("30-day preset spans %v", span)
	}

	calls.mu.Lock()
	last := calls.searches[len(calls.searches)-1]
	calls.mu.Unlock()
	if last.Query != "Initial" || last.Author != "Ada" || last.Since.IsZero() || last.Until.IsZero() {
		t.Fatalf("combined quick filters sent %+v", last)
	}

	clickHistoryToolbarButton(t, h.tester, "Date")
	h.refresh()
	h.chooseMenuItem(t, "Any date")
	h.waitFor(t, "the date-cleared history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Since.IsZero()
	})
	if err := h.tester.Click("Clear search"); err != nil {
		t.Fatalf("clear the quick search: %v", err)
	}
	h.waitFor(t, "the search-cleared history", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Query == ""
	})
}

type professionalHistoryRefSession struct {
	fakeSession
	commits []repository.Commit
}

func (s professionalHistoryRefSession) SearchCommits(context.Context, repository.CommitFilter) ([]repository.Commit, error) {
	return s.commits, nil
}

func TestProfessionalHistoryLanesRefsAndFileCount(t *testing.T) {
	now := time.Now().Unix()
	commits := []repository.Commit{
		{Hash: "merge000000000000000000000000000000000000", ShortHash: "merge00", Subject: "Merge feature",
			AuthorName: "Ada", AuthorEmail: "ada@example.com", UnixTimestamp: now,
			Parents: []string{"main0000000000000000000000000000000000000", "side0000000000000000000000000000000000000"},
			Marks: &repository.CommitMarks{
				Tags: []string{"v1.0"},
				Refs: []repository.CommitRef{
					{Name: "main", Kind: repository.CommitRefBranch, Head: true},
					{Name: "feature", Kind: repository.CommitRefBranch},
				},
			}},
		{Hash: "main0000000000000000000000000000000000000", ShortHash: "main000", Subject: "Main work",
			AuthorName: "Ada", AuthorEmail: "ada@example.com", UnixTimestamp: now - 60,
			Parents: []string{"root0000000000000000000000000000000000000"}},
		{Hash: "side0000000000000000000000000000000000000", ShortHash: "side000", Subject: "Side work",
			AuthorName: "Grace", AuthorEmail: "grace@example.com", UnixTimestamp: now - 120,
			Parents: []string{"root0000000000000000000000000000000000000"}},
		{Hash: "root0000000000000000000000000000000000000", ShortHash: "root000", Subject: "Root commit",
			AuthorName: "Ada", AuthorEmail: "ada@example.com", UnixTimestamp: now - 180},
	}

	a := newApp(fakeOpener{})
	a.snapshot = repository.Snapshot{Commits: commits}
	a.historyFilter.applied = repository.CommitFilter{Branch: "main"}
	a.historyFilter.draft = a.historyFilter.applied
	layout, lanes := a.historyGraphLayoutFor(commits)
	if lanes < 2 || layout.len() != len(commits) {
		t.Fatalf("merge history layout has %d lanes for %d commits", lanes, layout.len())
	}
	again, againLanes := a.historyGraphLayoutFor(commits)
	if again != layout || againLanes != lanes {
		t.Fatal("history lane layout was not reused for the same commits")
	}
	if got := historyBranchRefNames(commits[0]); got != "HEAD · main, feature" {
		t.Fatalf("branch ref summary = %q", got)
	}

	h := menuTestApp(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the initial history", func() bool { return !h.app.historyFilter.loading })
	a = h.app
	snapshot := a.snapshot
	snapshot.Branch = "main"
	snapshot.HeadHash = commits[0].Hash
	snapshot.Commits = commits
	snapshot.Branches = append(snapshot.Branches, repository.Branch{Name: "feature", Subject: "Merge feature"})
	a.snapshot = snapshot
	a.settings.CommitInfoCollapsed = false
	a.session = professionalHistoryRefSession{fakeSession: fakeSession{snapshot: snapshot}, commits: commits}
	a.historyFilter = commitQuery{
		applied: repository.CommitFilter{Branch: "main"}, draft: repository.CommitFilter{Branch: "main"},
		defaulted: true, matches: commits, limit: repository.SnapshotCommitLimit,
	}
	a.selectedCommit = 0
	a.resetCommitDetails()
	h.refresh()
	h.settle(t)
	h.waitFor(t, "the selected commit files", func() bool {
		return a.commitFilesHash == commits[0].Hash && len(a.commitFiles) == 2 && !a.commitFilesLoading
	})
	h.refresh()

	if !h.tester.HasText("HEAD · main") || !h.tester.HasText("feature") {
		t.Fatalf("the history row does not show branch refs: %q", h.texts())
	}
	if !h.tester.HasText("Branches: HEAD · main, feature") {
		t.Fatalf("the detail header does not show branch refs: %q", h.texts())
	}
	if !h.tester.HasText("2 files") {
		t.Fatalf("the detail header does not show the file count: %q", h.texts())
	}
}

func TestProfessionalHistoryQuickBarFoldsForNarrowPanes(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot = repository.Snapshot{
		Branch:   "main",
		Branches: []repository.Branch{{Name: "main", Head: true}},
		Commits:  []repository.Commit{{Hash: "abc", ShortHash: "abc", Subject: "Root"}},
	}
	a.historyFilter.applied = repository.CommitFilter{Branch: "main"}
	a.historyFilter.draft = a.historyFilter.applied
	a.historyFilter.defaulted = true

	render := func(width float32) *ui.Tester {
		tt := ui.NewTester(a.professionalHistoryQuickBar, width, 120)
		for range 4 {
			tt.Frame()
		}
		return tt
	}
	assertButton := func(t *testing.T, tester *ui.Tester, width float32, label string) {
		t.Helper()
		info, ok := tester.AccessNamed(label)
		if !ok {
			t.Fatalf("history quick filter %q is missing: %q", label, tester.Texts())
		}
		if info.Role != ui.RoleButton && info.Role != ui.RoleMenuButton && info.Role != ui.RolePopUpButton {
			t.Fatalf("history quick filter %q has role %v, want a button", label, info.Role)
		}
		if info.Disabled || info.Offscreen || info.Bounds.W <= 34 || info.Bounds.H <= 0 {
			t.Fatalf("history quick filter %q has no room for its visible label: %+v", label, info.Bounds)
		}
		if info.Bounds.X < -0.5 || info.Bounds.X+info.Bounds.W > width+0.5 ||
			info.Bounds.Y < -0.5 || info.Bounds.Y+info.Bounds.H > 120.5 {
			t.Fatalf("history quick filter %q overflows %.0f DIP: %+v", label, width, info.Bounds)
		}
	}

	wide := render(560)
	defer wide.Close()
	for _, want := range []string{"main", "User", "Date", "Highlight commit", "Sort"} {
		if !wide.HasText(want) {
			t.Fatalf("wide history ribbon is missing %q: %q", want, wide.Texts())
		}
		assertButton(t, wide, 560, want)
	}
	if _, ok := wide.AccessNamed("Search commits"); !ok {
		t.Fatal("wide history ribbon has no search field")
	}
	assertButton(t, wide, 560, "More history actions")

	narrow := render(320)
	defer narrow.Close()
	if search, ok := narrow.AccessNamed("Search commits"); !ok {
		t.Fatal("narrow history ribbon lost its search field")
	} else if search.Bounds.W < 110 || search.Bounds.X < -0.5 || search.Bounds.X+search.Bounds.W > 320.5 {
		t.Fatalf("narrow history search overflows 320 DIP: %+v", search.Bounds)
	}
	assertButton(t, narrow, 320, "main")
	assertButton(t, narrow, 320, "More history actions")
	for _, hidden := range []string{"User", "Date", "Highlight commit", "Sort"} {
		if _, ok := narrow.AccessNamed(tr(hidden)); ok {
			t.Fatalf("narrow history ribbon kept wide-only control %q: %q", hidden, narrow.Texts())
		}
	}

	previousLanguage := currentLanguage
	currentLanguage = "zh-Hans"
	defer func() { currentLanguage = previousLanguage }()
	chinese := render(260)
	defer chinese.Close()
	for _, want := range []string{"main", "更多历史操作"} {
		if _, ok := chinese.AccessNamed(want); !ok {
			t.Fatalf("narrow Chinese history ribbon is missing %q: %q", want, chinese.Texts())
		}
		assertButton(t, chinese, 260, want)
	}
	for _, hidden := range []string{"User", "Date", "Highlight commit", "Sort"} {
		if _, ok := chinese.AccessNamed(tr(hidden)); ok {
			t.Fatalf("narrow Chinese history ribbon kept wide-only control %q: %q", hidden, chinese.Texts())
		}
	}
}

// When the History pane folds its secondary filters away, More must still
// expose the author and sort entries instead of removing them from reach.
func TestProfessionalHistoryNarrowMoreMenuKeepsAuthorAndSort(t *testing.T) {
	h := menuTestApp(t)
	h.tester.Resize(1000, 800)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the initial history", func() bool { return !h.app.historyFilter.loading })
	for range 4 {
		h.refresh()
	}
	divider := historyPaneDividerBounds(t, h.tester)
	for _, hidden := range []string{"User", "Sort"} {
		if _, ok := historyLeftPaneButtonBounds(h.tester, hidden, professionalRailWidth, divider.X); ok {
			t.Fatalf("narrow History kept direct control %q: %q", hidden, h.texts())
		}
	}
	openHistoryMoreMenu(t, h)
	h.requireMenuLabels(t, "Filter commits", "User", "Date", "Highlight commit", "Sort")
}

func TestProfessionalHistoryStartsWith55PercentList(t *testing.T) {
	a := newApp(fakeOpener{})
	if got := *a.historyPanePercent(); got != historyDefaultPanePercent {
		t.Fatalf("default History split = %v%%, want %v%%", got, historyDefaultPanePercent)
	}
	a.historyFilter.panePercent = 62
	if got := *a.historyPanePercent(); got != 62 {
		t.Fatalf("user History split = %v%%, want 62%%", got)
	}
}

func TestProfessionalHistoryChineseAndFallbackLabels(t *testing.T) {
	if got := i18n.Tr("Scope", "zh-Hans"); got != "范围" {
		t.Fatalf("Simplified Chinese Scope = %q", got)
	}
	if got := i18n.Tr("More filters", "zh-Hans"); got != "更多筛选" {
		t.Fatalf("Simplified Chinese More filters = %q", got)
	}
	if got := i18n.Tr("Scope", "en"); got != "Scope" {
		t.Fatalf("English fallback Scope = %q", got)
	}
}

func TestProfessionalHistoryScreenshot(t *testing.T) {
	dir := os.Getenv("MYGO_SHOTS")
	if dir == "" {
		t.Skip("set MYGO_SHOTS to a directory to write screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a, tt, updated := newScreenshotHarness(t, false)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading &&
			a.commitFilesHash != "" && !a.commitFilesLoading && a.commitDiffState != nil
	})
	for _, want := range []string{
		branchFilterLabel(a.snapshot.Branches, a.historyFilter.applied.Branch),
		"Search commits",
		"More history actions",
	} {
		if _, ok := tt.AccessNamed(want); !ok {
			t.Fatalf("the history screenshot is missing %q: %q", want, tt.Texts())
		}
	}
	saveScreenshot(t, dir, "professional-history-light", tt)
}

func TestParityHistoryLayoutAndQuickControls(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1864, 900)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading &&
			len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	if !tt.HasText("Add native file diffs and staging") || !tt.HasText("Commit files") {
		t.Fatalf("History did not render its commit list and detail: %q", tt.Texts())
	}
	if !tt.HasText("a1b2c3d4") {
		t.Fatalf("History row did not show an eight-character hash: %q", tt.Texts())
	}
	if !tt.HasText("3 files") {
		t.Fatalf("History detail did not show the file count: %q", tt.Texts())
	}
	if tt.HasText("Changed files") {
		t.Fatalf("History still shows the old inline diff card title: %q", tt.Texts())
	}
	for _, label := range []string{
		branchFilterLabel(a.snapshot.Branches, a.historyFilter.applied.Branch),
		"Search commits",
		"User",
		"Date",
		"Highlight commit",
		"Sort",
		"More history actions",
	} {
		if _, ok := tt.AccessNamed(label); !ok {
			t.Fatalf("History toolbar is missing %q: %q", label, tt.Texts())
		}
	}
	more, ok := tt.AccessNamed("More history actions")
	if !ok {
		t.Fatalf("History toolbar More action is missing: %q", tt.Texts())
	}
	header, ok := tt.Find("Commit files")
	if !ok {
		t.Fatalf("History detail file header is missing: %q", tt.Texts())
	}
	if more.Bounds.X >= header.X {
		t.Fatalf("History toolbar More action %v is not left of the detail header %v", more.Bounds, header)
	}
	var toolbar ui.Rect
	toolbarFound := false
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleToolbar || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		if !toolbarFound || info.Bounds.W < toolbar.W {
			toolbar, toolbarFound = info.Bounds, true
		}
	}
	if !toolbarFound {
		t.Fatal("History has no accessible toolbar")
	}
	windowToolbarY := toolbar.Y + titleBarHeight
	if windowToolbarY < 100.5 || windowToolbarY > 101.5 || toolbar.H < 43.5 || toolbar.H > 44.5 {
		t.Fatalf("History toolbar = %v, want window y=101 height=44", toolbar)
	}
	if header.X < professionalRailWidth+historyReferencePaneWidth {
		t.Fatalf("History detail did not stay right of the 765-DIP list: %v", header)
	}
	divider := historyPaneDividerBounds(t, tt)
	paneWidth := divider.X + divider.W/2 - professionalRailWidth
	if paneWidth < historyReferencePaneWidth-1 || paneWidth > historyReferencePaneWidth+1 {
		t.Fatalf("History list width = %v, want %v", paneWidth, historyReferencePaneWidth)
	}
	firstRow, ok := tt.AccessByRole(ui.RoleListItem, "Add native file diffs and staging")
	if !ok {
		t.Fatalf("History list has no first commit row: %q", tt.Texts())
	}
	windowFirstRowY := firstRow.Bounds.Y + titleBarHeight
	if windowFirstRowY < 144.5 || windowFirstRowY > 145.5 {
		t.Fatalf("History first row y = %v, want 145", windowFirstRowY)
	}

	clickHistoryToolbarButton(t, tt, tr("More history actions"))
	menuLabels := []string{"Filter commits", "Clear all filters", "User", "Date", "Highlight commit", "Sort"}
	menuReady := false
	for range 20 {
		tt.Frame()
		texts := tt.Texts()
		menuReady = true
		for _, label := range menuLabels {
			if !slices.Contains(texts, label) {
				menuReady = false
			}
		}
		if menuReady {
			break
		}
	}
	if !menuReady {
		t.Fatalf("History More menu is missing its preserved filters: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	dragTo(t, tt, divider.X+divider.W/2, 200, 40, 0)
	tt.Frame()
	moved := historyPaneDividerBounds(t, tt)
	movedWidth := moved.X + moved.W/2 - professionalRailWidth
	if movedWidth < paneWidth+30 {
		t.Fatalf("History list did not follow the divider drag: %v -> %v", paneWidth, movedWidth)
	}
}

// At the 1864-DIP reference the auxiliary branch drawer shifts History right
// without narrowing its 765-DIP list, and the toolbar keeps author and sort
// controls on the same 145-DIP row.
func TestParityHistoryKeepsReferenceWidthWithBranchDrawer(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	tt.Resize(1864, 900)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading &&
			len(a.commitFiles) > 0 && !a.commitFilesLoading
	})

	before := historyPaneDividerBounds(t, tt)
	beforeWidth := before.X + before.W/2 - professionalRailWidth
	if beforeWidth < historyReferencePaneWidth-1 || beforeWidth > historyReferencePaneWidth+1 {
		t.Fatalf("History list width = %v, want %v", beforeWidth, historyReferencePaneWidth)
	}

	clickProfessionalButton(t, tt, tr("Branches"))
	settleShot(t, tt, updated, func() bool { return a.professionalAuxSectionForView() >= 0 })

	after := historyPaneDividerBounds(t, tt)
	auxWidth := a.professional.auxWidth
	if auxWidth <= 0 {
		auxWidth = professionalAuxWidthDefault
	}
	afterWidth := after.X + after.W/2 - professionalRailWidth - auxWidth
	if afterWidth < historyReferencePaneWidth-1 || afterWidth > historyReferencePaneWidth+1 {
		t.Fatalf("History list width with branch drawer = %v, want %v", afterWidth, historyReferencePaneWidth)
	}
	if after.X < before.X+auxWidth-1 {
		t.Fatalf("History list did not shift right with the branch drawer: %v -> %v", before.X, after.X)
	}
	for _, label := range []string{"User", "Sort"} {
		bounds, ok := historyLeftPaneButtonBounds(tt, label, professionalRailWidth+auxWidth, after.X)
		if !ok {
			t.Fatalf("History toolbar lost %q while the branch drawer was open: %q", label, tt.Texts())
		}
		if bounds.X < professionalRailWidth+auxWidth-0.5 {
			t.Fatalf("History toolbar %q stayed behind the branch drawer: %+v", label, bounds)
		}
	}
	firstRow, ok := tt.AccessByRole(ui.RoleListItem, "Add native file diffs and staging")
	if !ok {
		t.Fatalf("History list has no first commit row: %q", tt.Texts())
	}
	if windowFirstRowY := firstRow.Bounds.Y + titleBarHeight; windowFirstRowY < 144.5 || windowFirstRowY > 145.5 {
		t.Fatalf("History first row y with branch drawer = %v, want 145", windowFirstRowY)
	}
}

func TestParityHistoryDetailAuthorLineBesideAvatar(t *testing.T) {
	a, tt, updated := newScreenshotHarness(t, false)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading &&
			len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	tt.Frame()
	detail, ok := tt.Find("Commit files")
	if !ok {
		t.Fatalf("History detail file header is missing: %q", tt.Texts())
	}
	author, ok := tt.Find("Ada Lovelace <ada@example.com>")
	if !ok {
		t.Fatalf("History detail misses the author's name and address: %q", tt.Texts())
	}
	if author.W <= 0 || author.H <= 0 || author.X < detail.X || author.X+author.W > 1280 {
		t.Fatalf("author line %+v is not laid out in the right detail pane beside %v", author, detail)
	}
	var avatar ui.Rect
	found := false
	for _, node := range tt.AccessAll() {
		if node.Name == "Ada Lovelace" && node.Bounds.W > 0 &&
			node.Bounds.X >= detail.X-24 && node.Bounds.Y < detail.Y {
			avatar, found = node.Bounds, true
			break
		}
	}
	if !found {
		t.Fatalf("History detail shows no author avatar: %q", tt.Texts())
	}
	if author.X < avatar.X+avatar.W || author.Y+author.H <= avatar.Y || author.Y >= avatar.Y+avatar.H {
		t.Fatalf("author line %+v is not beside the avatar %+v on one row", author, avatar)
	}
	// The author line stays the author card trigger it was in History.
	trigger, ok := tt.AccessNamed("Show details for Ada Lovelace <ada@example.com>")
	if !ok {
		t.Fatalf("History detail author line is not the author card trigger: %q", tt.Texts())
	}
	if trigger.Bounds.W <= 0 || trigger.Bounds.X < detail.X-24 {
		t.Fatalf("author card trigger is outside the detail pane: %+v", trigger.Bounds)
	}
	if err := tt.Click("Show details for Ada Lovelace <ada@example.com>"); err != nil {
		t.Fatalf("click the author line: %v", err)
	}
	tt.Frame()
	if !a.authorCard.open {
		t.Fatalf("clicking the author line did not open the author card: %q", tt.Texts())
	}
}

func TestParityHistoryFilePreviewRestoresSelectionAndScroll(t *testing.T) {
	snapshot := screenshotSnapshot()
	base := snapshot.Commits[0]
	commits := make([]repository.Commit, 0, 60)
	for index := range 60 {
		commit := base
		commit.Hash = fmt.Sprintf("%040x", index+1)
		commit.ShortHash = commit.Hash[:7]
		commit.Subject = fmt.Sprintf("Commit %02d", index)
		commit.UnixTimestamp = int64(1_700_000_000 - index*60)
		commit.Parents = nil
		if index+1 < 60 {
			commit.Parents = []string{fmt.Sprintf("%040x", index+2)}
		}
		commits = append(commits, commit)
	}
	snapshot.Commits = commits
	snapshot.HeadHash = commits[0].Hash
	a, tt, updated := newScreenshotHarnessFor(t, false, snapshot)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading && len(a.visibleCommits()) > 45
	})
	a.selectedCommit = 45
	a.commitList.Choose(45)
	a.commitList.ScrollTo(40, s.Start)
	for range 4 {
		redraw()
		tt.Frame()
	}
	settleShot(t, tt, updated, func() bool {
		return a.commitFilesHash == commits[45].Hash && !a.commitFilesLoading
	})
	before, _ := a.commitList.Visible()
	if before <= 0 || before > 40 {
		t.Fatalf("History scroll before preview = %d, want a non-top offset up to 40", before)
	}
	if err := tt.Click("main.go"); err != nil {
		t.Fatalf("open a file preview: %v; texts %q", err, tt.Texts())
	}
	settleShot(t, tt, updated, func() bool {
		return a.historyFilter.filePreview.open && a.commitDiffHash == commits[45].Hash &&
			a.commitDiffPath == "main.go" && a.commitDiffState != nil && !a.commitDiffLoading
	})
	if !a.historyFilter.filePreview.open || a.commitDiffPath != "main.go" {
		t.Fatalf("file click did not replace the left list with its diff: %+v path=%q", a.historyFilter.filePreview, a.commitDiffPath)
	}
	if !tt.HasText(commits[45].Hash) || !tt.HasText("main.go") {
		t.Fatalf("file preview lacks its full hash or filename: %q", tt.Texts())
	}
	if err := tt.Click("Close file preview"); err != nil {
		t.Fatalf("close the file preview: %v", err)
	}
	settleShot(t, tt, updated, func() bool {
		return !a.historyFilter.filePreview.open && a.selectedCommit == 45
	})
	if a.historyFilter.filePreview.open || a.selectedCommit != 45 {
		t.Fatalf("closing preview did not restore the commit selection: %+v selected=%d",
			a.historyFilter.filePreview, a.selectedCommit)
	}
	after, _ := a.commitList.Visible()
	if after != before {
		t.Fatalf("closing preview restored scroll %d, want %d", after, before)
	}
	if !tt.HasText("Commit 45") {
		t.Fatalf("closing preview did not bring back the commit list: %q", tt.Texts())
	}
}

func TestParityHistoryFilePreviewSwitchesFiles(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	selected := base.snapshot.Commits[0]
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the selected commit files", func() bool {
		return !h.app.historyFilter.loading && h.app.commitFilesHash == selected.Hash &&
			len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	h.refresh()
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open the first History file preview: %v", err)
	}
	h.waitFor(t, "the first file preview", func() bool {
		return h.app.historyFilter.filePreview.open && h.app.commitDiffPath == "one.txt" &&
			h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()
	// The preview covers the left pane: its header names one.txt beside the
	// close control, left of the detail pane's file list.
	firstClose, ok := h.tester.Find("Close file preview")
	if !ok {
		t.Fatalf("the first preview has no close control: %q", h.texts())
	}
	firstTitle, ok := h.tester.Find("one.txt")
	if !ok || firstTitle.X+firstTitle.W > firstClose.X ||
		firstTitle.Y+firstTitle.H <= firstClose.Y || firstTitle.Y >= firstClose.Y+firstClose.H {
		t.Fatalf("the first preview header %+v is not beside its close control %+v: %q", firstTitle, firstClose, h.texts())
	}
	if err := h.tester.Click("two.txt"); err != nil {
		t.Fatalf("switch to the second History file preview: %v; texts %q", err, h.texts())
	}
	h.waitFor(t, "the switched file preview", func() bool {
		preview := h.app.historyFilter.filePreview
		return preview.open && preview.file.Path == "two.txt" &&
			h.app.commitDiffPath == "two.txt" && h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()

	// The left preview's header now names two.txt beside the close control.
	closeButton, ok := h.tester.Find("Close file preview")
	if !ok {
		t.Fatalf("the switched preview has no close control: %q", h.texts())
	}
	title, ok := h.tester.Find("two.txt")
	if !ok {
		t.Fatalf("the preview header does not name two.txt: %q", h.texts())
	}
	if title.X+title.W > closeButton.X || title.Y+title.H <= closeButton.Y || title.Y >= closeButton.Y+closeButton.H {
		t.Fatalf("the preview header %+v is not beside the close control %+v", title, closeButton)
	}
	// Every one.txt still on screen belongs to the right-hand detail list.
	// The left preview must not keep the old file's title or diff.
	leftEdge := closeButton.X + closeButton.W
	oldFile, ok := h.tester.Find("one.txt")
	if !ok {
		t.Fatalf("the detail file list lost one.txt: %q", h.texts())
	}
	if oldFile.X < leftEdge {
		t.Fatalf("the left preview kept the old file %+v, want it right of %v", oldFile, leftEdge)
	}
	for _, node := range h.tester.AccessAll() {
		if node.Name == "one.txt" && node.Bounds.W > 0 && node.Bounds.X < leftEdge {
			t.Fatalf("the old diff stayed in the left preview: %+v (left pane ends at %v)", node.Bounds, leftEdge)
		}
	}
	// The right detail keeps both changed-file rows beside the preview.
	for _, label := range []string{
		"Diff statistics for one.txt: 8 additions, 2 deletions",
		"Diff statistics for two.txt: 1 additions, 9 deletions",
	} {
		row, ok := h.tester.Find(label)
		if !ok {
			t.Fatalf("the right detail lost the file row %q: %q", label, h.texts())
		}
		if row.X < leftEdge {
			t.Fatalf("the detail file row %q sits in the left preview: %+v", label, row)
		}
	}
	if !calls.has("commit-file-diff:" + selected.Hash + ":two.txt") {
		t.Fatalf("switching files did not read two.txt's diff: %v", calls.all())
	}
}

type parityBlockingHistorySession struct {
	fakeSession
	blockHash string
	started   chan struct{}
	release   chan struct{}
}

func (s parityBlockingHistorySession) CommitFiles(ctx context.Context, commit repository.Commit) ([]repository.CommitFile, error) {
	if commit.Hash == s.blockHash {
		select {
		case s.started <- struct{}{}:
		default:
		}
		select {
		case <-s.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return s.fakeSession.CommitFiles(ctx, commit)
}

func TestParityHistoryPreviewSurvivesLateCommitFiles(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	initial := base.snapshot.Commits[1]
	started, release := make(chan struct{}, 1), make(chan struct{})
	h.app.session = parityBlockingHistorySession{
		fakeSession: base, blockHash: initial.Hash, started: started, release: release,
	}
	h.openSection(t, sectionHistory)
	first := base.snapshot.Commits[0]
	h.waitFor(t, "the first commit's files", func() bool {
		return !h.app.historyFilter.loading && h.app.commitFilesHash == first.Hash &&
			len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	if err := h.tester.Click("Initial commit"); err != nil {
		t.Fatalf("select the commit with a pending file read: %v", err)
	}
	h.refresh()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the selected commit did not start reading its files")
	}
	h.waitFor(t, "the pending commit file read", func() bool {
		return h.app.selectedCommit == 1 && h.app.commitFilesHash == initial.Hash && h.app.commitFilesLoading
	})
	if err := h.tester.Click("two.txt"); err != nil {
		t.Fatalf("open a file preview while commit files are pending: %v; texts %q", err, h.texts())
	}
	h.waitFor(t, "the preview opened during the pending read", func() bool {
		preview := h.app.historyFilter.filePreview
		return preview.open && preview.commit.Hash == initial.Hash && preview.file.Path == "two.txt" &&
			h.app.commitDiffHash == initial.Hash && h.app.commitDiffPath == "two.txt" && !h.app.commitDiffLoading
	})
	close(release)
	h.waitFor(t, "the late commit file read", func() bool {
		return h.app.commitFilesHash == initial.Hash && len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	h.settle(t)
	h.refresh()
	preview := h.app.historyFilter.filePreview
	if !preview.open || preview.commit.Hash != initial.Hash || preview.file.Path != "two.txt" {
		t.Fatalf("late commit files changed the open preview: %+v", preview)
	}
	if h.app.selectedCommitFile != 1 || h.app.commitDiffHash != initial.Hash || h.app.commitDiffPath != "two.txt" {
		t.Fatalf("late commit files replaced the preview file: selected=%d diff=%s:%s",
			h.app.selectedCommitFile, h.app.commitDiffHash, h.app.commitDiffPath)
	}
	wrong := "commit-file-diff:" + initial.Hash + ":one.txt"
	if slices.Contains(calls.all(), wrong) {
		t.Fatalf("right-pane detail read replaced the open preview diff with %q", wrong)
	}
}

type parityHistorySearchSession struct {
	fakeSession
	queries chan string
}

func (s parityHistorySearchSession) SearchCommits(_ context.Context, filter repository.CommitFilter) ([]repository.Commit, error) {
	select {
	case s.queries <- filter.Query:
	default:
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	matches := make([]repository.Commit, 0, len(s.snapshot.Commits))
	for _, commit := range s.snapshot.Commits {
		if query != "" && !strings.Contains(strings.ToLower(commit.Subject), query) {
			continue
		}
		matches = append(matches, commit)
		if filter.Limit > 0 && len(matches) == filter.Limit {
			break
		}
	}
	return matches, nil
}

func TestParityHistoryMultiSearchWildcardAndFilterIsolation(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	base.snapshot.Commits = []repository.Commit{
		{Hash: "a000000000000000000000000000000000000001", ShortHash: "a000000", Subject: "Add parser", AuthorName: "Ada"},
		{Hash: "b000000000000000000000000000000000000002", ShortHash: "b000000", Subject: "Fix parser", AuthorName: "Ada"},
		{Hash: "c000000000000000000000000000000000000003", ShortHash: "c000000", Subject: "Document release", AuthorName: "Ada"},
	}
	queries := make(chan string, 8)
	h.app.session = parityHistorySearchSession{fakeSession: base, queries: queries}
	h.openSection(t, sectionHistory)
	h.waitFor(t, "the initial history", func() bool { return !h.app.historyFilter.loading })
	h.app.historyFilter.draft.Query = "Add|Fix"
	h.app.filterTarget = sectionHistory
	h.app.applyCommitFilter()
	h.waitFor(t, "the OR-filtered history", func() bool {
		return !h.app.historyFilter.loading && len(h.app.historyFilter.matches) == 2
	})
	got := []string{<-queries, <-queries}
	slices.Sort(got)
	if !slices.Equal(got, []string{"Add", "Fix"}) {
		t.Fatalf("History OR search sent %v, want Add and Fix", got)
	}
	h.waitFor(t, "the first file list", func() bool { return len(h.app.commitFiles) > 0 && !h.app.commitFilesLoading })

	if err := h.tester.Click("Find a file"); err != nil {
		t.Fatalf("open the History file finder: %v", err)
	}
	h.refresh()
	h.tester.Type("one*")
	h.waitFor(t, "the wildcard file result", func() bool {
		return len(h.app.commitFileRows) == 1 && h.app.commitFileRows[0].path == "one.txt"
	})
	if !h.tester.HasText("one.txt") || h.tester.HasText("two.txt") {
		t.Fatalf("wildcard file search did not narrow to one.txt: %q", h.texts())
	}
	if err := h.tester.Focus("Find a file"); err != nil {
		t.Fatalf("focus the History file finder: %v", err)
	}
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("*.go")
	h.waitFor(t, "the empty wildcard file result", func() bool {
		return len(h.app.commitFileRows) == 0 && h.tester.HasText("No files match this filter")
	})

	// The file finder belongs to History: changing History's filter closes
	// both its preview and its file search instead of leaking into the next
	// result set.
	h.app.historyFilter.fileSearchOpen = false
	h.app.historyFilter.fileSearchQuery = ""
	h.refresh()
	h.waitFor(t, "the file list restored", func() bool { return len(h.app.commitFileRows) == 2 })
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open the History file preview: %v", err)
	}
	h.waitFor(t, "the file preview", func() bool { return h.app.historyFilter.filePreview.open })
	clickHistoryToolbarButton(t, h.tester,
		branchFilterLabel(h.app.snapshot.Branches, h.app.historyFilter.applied.Branch))
	h.refresh()
	h.chooseMenuItem(t, "All branches")
	h.waitFor(t, "the preview cleared by the branch filter", func() bool {
		return !h.app.historyFilter.loading && h.app.historyFilter.applied.Branch == "" &&
			!h.app.historyFilter.filePreview.open && !h.app.historyFilter.fileSearchOpen
	})
	if h.app.historyFilter.filePreview.open || h.app.historyFilter.fileSearchOpen {
		t.Fatal("changing History's filter left the previous file preview or search active")
	}
}

func TestParityHistoryScreenshot(t *testing.T) {
	dir := os.Getenv("MYGO_SHOTS")
	if dir == "" {
		t.Skip("set MYGO_SHOTS to a directory to write screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a, tt, updated := newScreenshotHarness(t, false)
	a.setWorkspaceTab(sectionHistory)
	settleShot(t, tt, updated, func() bool {
		return a.workspaceTab == sectionHistory && !a.historyFilter.loading &&
			len(a.commitFiles) > 0 && !a.commitFilesLoading
	})
	saveScreenshot(t, dir, "parity-history-light", tt)
}
