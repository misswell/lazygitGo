package app

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type parityCompareWindowFactory struct {
	mu      sync.Mutex
	windows []*parityCompareTestWindow
}

func (f *parityCompareWindowFactory) open(spec compareWindowSpec, view func()) (compareWindow, error) {
	w := &parityCompareTestWindow{
		spec: spec, view: view, width: spec.Width, height: spec.Height,
		ready: make(chan struct{}, 1),
	}
	f.mu.Lock()
	f.windows = append(f.windows, w)
	f.mu.Unlock()
	return w, nil
}

func (f *parityCompareWindowFactory) all() []*parityCompareTestWindow {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*parityCompareTestWindow(nil), f.windows...)
}

func (f *parityCompareWindowFactory) last(t *testing.T) *parityCompareTestWindow {
	t.Helper()
	windows := f.all()
	if len(windows) == 0 {
		t.Fatal("no comparison window was opened")
	}
	return windows[len(windows)-1]
}

type parityCompareTestWindow struct {
	spec  compareWindowSpec
	view  func()
	ready chan struct{}

	mu       sync.Mutex
	pending  []func()
	width    int
	height   int
	focused  int
	closed   bool
	onClosed func()
}

func (w *parityCompareTestWindow) Update(fn func()) {
	if fn == nil {
		return
	}
	w.mu.Lock()
	w.pending = append(w.pending, fn)
	w.mu.Unlock()
	select {
	case w.ready <- struct{}{}:
	default:
	}
}

func (w *parityCompareTestWindow) Close() {
	w.mu.Lock()
	first := !w.closed
	w.closed = true
	closed := w.onClosed
	w.mu.Unlock()
	if first && closed != nil {
		closed()
	}
}

func (w *parityCompareTestWindow) Focus() {
	w.mu.Lock()
	w.focused++
	w.mu.Unlock()
}

func (w *parityCompareTestWindow) Size() (int, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.width, w.height
}

func (w *parityCompareTestWindow) SetSize(width, height int) {
	w.mu.Lock()
	w.width, w.height = width, height
	w.mu.Unlock()
}

func (w *parityCompareTestWindow) OnClosed(fn func()) {
	w.mu.Lock()
	w.onClosed = fn
	closed := w.closed
	w.mu.Unlock()
	if closed && fn != nil {
		fn()
	}
}

func (w *parityCompareTestWindow) NativeWindow() *mygo.Window { return nil }

func (w *parityCompareTestWindow) runPending() {
	for {
		w.mu.Lock()
		pending := w.pending
		w.pending = nil
		w.mu.Unlock()
		for {
			select {
			case <-w.ready:
			default:
				goto drained
			}
		}
	drained:
		if len(pending) == 0 {
			return
		}
		for _, fn := range pending {
			func() {
				defer recoverBackgroundLog()
				fn()
			}()
		}
	}
}

func waitParityCompareWindow(t *testing.T, w *parityCompareTestWindow, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w.runPending()
		if tt != nil {
			tt.Frame()
		}
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		select {
		case <-w.ready:
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func parityCompareWindowTester(t *testing.T, w *parityCompareTestWindow) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(w.view, float32(w.spec.Width), float32(w.spec.Height))
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt
}

type parityCompareSession struct {
	fakeSession
	comparison   repository.CommitComparison
	compareFiles []repository.CommitFile
	commitFiles  []repository.CommitFile
}

func (s *parityCompareSession) CompareCommits(_ context.Context, from, to string, limit int) (repository.CommitComparison, error) {
	s.calls.record("compare-commits:" + from + ":" + to + ":" + strconv.Itoa(limit))
	return s.comparison, nil
}

func (s *parityCompareSession) CompareFiles(_ context.Context, from, to string, options repository.DiffOptions) ([]repository.CommitFile, error) {
	s.calls.record("compare-files:" + from + ":" + to + ":" +
		strconv.FormatBool(options.IgnoreWhitespace) + ":" + strconv.Itoa(options.ContextLines))
	if s.compareFiles == nil {
		return s.fakeSession.CompareFiles(context.Background(), from, to, options)
	}
	return append([]repository.CommitFile(nil), s.compareFiles...), nil
}

func (s *parityCompareSession) CommitFiles(_ context.Context, commit repository.Commit) ([]repository.CommitFile, error) {
	if s.commitFiles == nil {
		return s.fakeSession.CommitFiles(context.Background(), commit)
	}
	s.calls.record("commit-files:" + commit.Hash)
	return append([]repository.CommitFile(nil), s.commitFiles...), nil
}

type parityCompareFailFactory struct{ calls int }

func (f *parityCompareFailFactory) open(compareWindowSpec, func()) (compareWindow, error) {
	f.calls++
	return nil, errors.New("native window unavailable")
}

func parityFetchCalls(calls *callRecorder) int {
	count := 0
	for _, call := range calls.all() {
		if strings.HasPrefix(call, "fetch") {
			count++
		}
	}
	return count
}

func TestParityCompareProfessionalShortcutAndButtonOpenIndependentWindow(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.waitFor(t, "the main working-tree diff", func() bool { return h.app.diffState != nil })
	fetchBefore := parityFetchCalls(calls)
	tab, selected, diff := h.app.workspaceTab, h.app.selectedFile, h.app.diffState
	factory := &parityCompareWindowFactory{}
	h.app.compare.windowFactory = factory.open
	h.app.compare.windowParentSize = func() (int, int) { return 1400, 900 }

	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	first := factory.last(t)
	if first.spec.Width != 1300 || first.spec.Height != 800 {
		t.Fatalf("comparison window = %dx%d, want parent minus 100", first.spec.Width, first.spec.Height)
	}
	if first.focused == 0 || first.spec.Parent != h.app.window {
		t.Fatalf("comparison window did not focus under the parent: focused=%d", first.focused)
	}
	if h.app.compare.window == nil || h.app.workspaceTab != tab || h.app.selectedFile != selected || h.app.diffState != diff {
		t.Fatal("Cmd+Shift+B changed the main workspace or selection")
	}
	child := parityCompareWindowTester(t, first)
	if _, ok := child.AccessNamed("From ref"); !ok {
		t.Fatal("comparison window has no From ref input")
	}
	if _, ok := child.AccessNamed("To ref"); !ok {
		t.Fatal("comparison window has no To ref input")
	}

	first.Close()
	if h.app.compare.window != nil || h.app.workspaceTab != tab || h.app.selectedFile != selected || h.app.diffState != diff {
		t.Fatal("closing the comparison window changed the main workspace")
	}
	clickProfessionalButton(t, h.tester, "Open branch comparison")
	if len(factory.all()) != 2 || h.app.compare.window == nil {
		t.Fatal("the Compare button did not open a fresh native comparison window")
	}
	if h.app.workspaceTab != tab || h.app.selectedFile != selected || h.app.diffState != diff {
		t.Fatal("the Compare button changed the main workspace or selection")
	}
	if parityFetchCalls(calls) != fetchBefore {
		t.Fatal("opening Compare fetched automatically")
	}
	factory.last(t).Close()
}

func TestParityCompareClassicAndMissingWindowStayEmbedded(t *testing.T) {
	t.Run("classic layout", func(t *testing.T) {
		h := menuTestApp(t)
		h.app.settings.ClassicLayout = true
		factory := &parityCompareWindowFactory{}
		h.app.compare.windowFactory = factory.open
		h.app.setWorkspaceTab(sectionStash)
		h.refresh()
		h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
		h.refresh()
		if len(factory.all()) != 0 || h.app.compare.window != nil || h.app.workspaceTab != sectionCompare {
			t.Fatal("classic layout did not keep Compare embedded in the workspace")
		}
		if _, ok := h.tester.AccessNamed("From ref"); !ok {
			t.Fatal("embedded classic Compare has no From ref input")
		}
	})

	t.Run("no native window", func(t *testing.T) {
		h := menuTestApp(t)
		h.app.setWorkspaceTab(sectionStash)
		h.refresh()
		h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
		h.refresh()
		if h.app.compare.window != nil || h.app.workspaceTab != sectionCompare {
			t.Fatal("professional layout without a window did not fall back to embedded Compare")
		}
	})

	t.Run("native window failure", func(t *testing.T) {
		h := menuTestApp(t)
		factory := &parityCompareFailFactory{}
		h.app.compare.windowFactory = factory.open
		h.app.setWorkspaceTab(sectionStash)
		h.refresh()
		h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
		h.refresh()
		if factory.calls != 1 || h.app.compare.window != nil || h.app.workspaceTab != sectionCompare {
			t.Fatal("a failed native window did not fall back to embedded Compare")
		}
	})
}

func TestParityCompareWindowDimensionsAndNarrowLayout(t *testing.T) {
	base := appWindowOptions(nil)
	minWidth := max(base.MinWidth-compareWindowSizeInset, 420)
	minHeight := max(base.MinHeight-compareWindowSizeInset, 300)
	for _, tc := range []struct {
		parentWidth, parentHeight int
		wantWidth, wantHeight     int
	}{
		{1400, 900, 1300, 800},
		{720, 480, minWidth, minHeight},
		{400, 300, minWidth, minHeight},
		{0, 0, max(base.Width-compareWindowSizeInset, minWidth), max(base.Height-compareWindowSizeInset, minHeight)},
	} {
		width, height, gotMinWidth, gotMinHeight := compareWindowDimensions(tc.parentWidth, tc.parentHeight)
		if width != tc.wantWidth || height != tc.wantHeight || gotMinWidth != minWidth || gotMinHeight != minHeight {
			t.Fatalf("dimensions for %dx%d = %dx%d min %dx%d, want %dx%d min %dx%d",
				tc.parentWidth, tc.parentHeight, width, height, gotMinWidth, gotMinHeight,
				tc.wantWidth, tc.wantHeight, minWidth, minHeight)
		}
	}
	if minWidth >= compareWindowCompactWidth {
		t.Fatalf("minimum comparison width %d does not exercise the compact layout", minWidth)
	}

	h := menuTestApp(t)
	factory := &parityCompareWindowFactory{}
	h.app.compare.windowFactory = factory.open
	h.app.compare.windowParentSize = func() (int, int) { return 720, 900 }
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	window := factory.last(t)
	if window.spec.Width != minWidth {
		t.Fatalf("narrow window width = %d, want %d", window.spec.Width, minWidth)
	}
	child := parityCompareWindowTester(t, window)
	if err := child.Click("Compare"); err != nil {
		t.Fatalf("start narrow comparison: %v", err)
	}
	host := h.app.compare.window
	waitParityCompareWindow(t, window, child, "the narrow comparison", func() bool {
		return host != nil && len(host.state.files) == 2 && host.state.diffState != nil && !host.state.diffLoading
	})
	search, found := child.AccessByRole(ui.RoleTextField, "Search files")
	if !found {
		t.Fatal("narrow comparison is missing the file filter")
	}
	diff, found := child.AccessByRole(ui.RoleRegion, "File diff")
	if !found {
		t.Fatal("narrow comparison is missing the inline diff")
	}
	if search.Bounds.W <= compareWindowFileListWidth || diff.Bounds.Y <= search.Bounds.Y {
		t.Fatalf("narrow layout did not stack panes: search=%+v diff=%+v", search.Bounds, diff.Bounds)
	}
}

func TestParityCompareRefsModesFilesCommitsTreeAndOptions(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	session := &parityCompareSession{
		fakeSession: h.app.session.(fakeSession),
		comparison: repository.CommitComparison{
			MergeBase: "base1234567890",
			Ahead: []repository.Commit{{
				Hash: "side1234567", ShortHash: "side123", Subject: "Side work", AuthorName: "Ada",
			}},
		},
		compareFiles: []repository.CommitFile{
			{Path: "src/compare-one.txt", Status: "M", LinesAdded: 2, LinesDeleted: 1},
			{Path: "root.txt", Status: "A", LinesAdded: 1, LinesDeleted: 2},
		},
		commitFiles: []repository.CommitFile{
			{Path: "src/one.txt", Status: "M", LinesAdded: 8, LinesDeleted: 2},
			{Path: "two.txt", Status: "M", LinesAdded: 1, LinesDeleted: 9},
		},
	}
	h.app.session = session
	fetchBefore := parityFetchCalls(calls)
	factory := &parityCompareWindowFactory{}
	h.app.compare.windowFactory = factory.open
	h.app.compare.windowParentSize = func() (int, int) { return 1400, 900 }
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	window := factory.last(t)
	child := parityCompareWindowTester(t, window)
	host := h.app.compare.window

	host.fromSig.Set("main")
	host.toSig.Set("feature")
	child.Frame()
	if host.state.from != "main" || host.state.to != "feature" {
		t.Fatalf("input bindings = %q to %q", host.state.from, host.state.to)
	}
	if !child.HasText("Shows what merging feature into main would bring in.") {
		t.Fatal("branch-mode direction is wrong")
	}
	if err := child.Click("Exact difference"); err != nil {
		t.Fatalf("click Exact difference: %v", err)
	}
	if host.state.mode != compareModeExact || !child.HasText("Shows every difference from main to feature, including changes made on either side.") {
		t.Fatal("Exact difference did not preserve From-to-To direction")
	}
	if err := child.Click("Compare"); err != nil {
		t.Fatalf("start exact comparison: %v", err)
	}
	waitParityCompareWindow(t, window, child, "the exact comparison", func() bool {
		return !host.state.filesLoading && host.state.mode == compareModeExact &&
			len(host.state.files) == 2 && host.state.commits.loaded &&
			host.state.commits.diffState != nil && !host.state.commits.diffLoading
	})
	if !calls.has("compare-commits:main:feature:"+strconv.Itoa(repository.CompareCommitsLimit)) ||
		!calls.has("compare-files:main:feature:false:3") {
		t.Fatal("Exact difference did not read main to feature")
	}

	if err := child.Click("Branch changes"); err != nil {
		t.Fatalf("click Branch changes: %v", err)
	}
	waitParityCompareWindow(t, window, child, "the branch comparison", func() bool {
		return !host.state.filesLoading && host.state.mode == compareModeBranch &&
			host.state.appliedBase == "base1234567890" && host.state.commits.loaded &&
			!host.state.commits.message.loading && host.state.commits.diffState != nil &&
			!host.state.commits.diffLoading
	})
	if !calls.has("compare-files:base1234567890:feature:false:3") ||
		!calls.has("commit-files:side1234567") ||
		!calls.has("commit-file-diff:side1234567:src/one.txt") {
		t.Fatal("Branch changes did not compare the merge base with feature and read its commits")
	}
	if !child.HasText("Only in feature · 1") || !child.HasText("Side work") || !child.HasText("Existing body") {
		t.Fatal("commit comparison details are missing")
	}

	waitParityCompareWindow(t, window, child, "the inherited commit file tree", func() bool {
		return host.state.fileTree && len(host.state.commits.fileRows) == 3 &&
			parityDirectoryRow(host.state.commits.fileRows, "src") >= 0
	})
	host.toggleFileTree()
	if host.state.fileTree || len(host.state.commits.fileRows) != 2 ||
		parityDirectoryRow(host.state.commits.fileRows, "src") >= 0 {
		t.Fatal("switching the commit files to flat mode kept tree rows")
	}
	host.toggleFileTree()
	waitParityCompareWindow(t, window, child, "the commit file tree", func() bool {
		return len(host.state.commits.fileRows) == 3 && parityDirectoryRow(host.state.commits.fileRows, "src") >= 0
	})
	dir := parityDirectoryRow(host.state.commits.fileRows, "src")
	host.selectCommitFileRow(dir)
	child.Frame()
	if len(host.state.commits.fileRows) != 2 {
		t.Fatal("collapsing the commit directory kept its child visible")
	}
	host.selectCommitFileRow(parityDirectoryRow(host.state.commits.fileRows, "src"))
	child.Frame()
	if len(host.state.commits.fileRows) != 3 {
		t.Fatal("expanding the commit directory did not restore its child")
	}

	host.tabSig.Set(int(compareTabFiles))
	waitParityCompareWindow(t, window, child, "the file comparison", func() bool {
		return host.effectiveTab() == compareTabFiles && len(host.state.files) == 2 &&
			host.state.diffState != nil && !host.state.diffLoading
	})
	search, found := child.AccessByRole(ui.RoleTextField, "Search files")
	if !found {
		t.Fatal("comparison file filter is missing")
	}
	diff, found := child.AccessByRole(ui.RoleRegion, "File diff")
	if !found {
		t.Fatal("comparison file diff is missing")
	}
	if search.Bounds.W >= compareWindowFileListWidth || diff.Bounds.X-search.Bounds.X < compareWindowFileListWidth {
		t.Fatalf("wide file pane is not about 250 wide: search=%+v diff=%+v", search.Bounds, diff.Bounds)
	}

	host.searchSig.Set("root")
	waitParityCompareWindow(t, window, child, "a filtered file", func() bool {
		return len(host.state.fileRows) == 1 && host.state.files[host.state.selected].Path == "root.txt" &&
			host.state.diffState != nil && !host.state.diffLoading
	})
	host.searchSig.Set("")
	waitParityCompareWindow(t, window, child, "the restored file tree", func() bool {
		return len(host.state.fileRows) == 3 && parityDirectoryRow(host.state.fileRows, "src") >= 0
	})
	host.toggleFileTree()
	host.setDraftFrom("main")
	host.setDraftTo("feature")
	host.syncDraftSignals()
	if host.state.diffState == nil {
		t.Fatal("comparison diff vanished before option checks")
	}
	host.toggleDiffLayout()
	wantLayout := editor.DiffUnified
	if host.state.diffSplit {
		wantLayout = editor.DiffSplit
	}
	if host.state.diffState.Layout != wantLayout {
		t.Fatal("diff layout option was not applied to the comparison viewer")
	}
	host.toggleDiffWrap()
	host.toggleDiffConnectors()
	host.toggleDiffMovedLines()
	child.Frame()
	if host.state.diffState.Wrap != host.state.diffWrap || host.state.diffState.Connectors != host.state.diffConnectors {
		t.Fatal("diff wrap or connector option was not applied")
	}
	host.toggleMaximizeDiff()
	child.Frame()
	if !host.state.maxDiff || host.state.listCollapsed {
		t.Fatal("maximize diff did not collapse the side panes")
	}
	host.toggleMaximizeDiff()

	host.modeSig.Set(int(compareModeConflicts))
	waitParityCompareWindow(t, window, child, "conflict checks", func() bool {
		return host.state.mode == compareModeConflicts && !host.state.filesLoading &&
			len(host.state.conflicts.check.Conflicts) == 2 && len(host.state.files) == 2
	})
	child.Frame()
	if !child.HasText("Read-only") || !child.HasText("2 files would conflict merging feature into main") {
		t.Fatal("conflict comparison did not show its read-only summary")
	}
	if parityFetchCalls(calls) != fetchBefore {
		t.Fatal("comparison reads fetched automatically or wrote the repository")
	}
}

func parityDirectoryRow(rows []fileTreeRow, path string) int {
	for index, row := range rows {
		if row.isDirectory() && row.path == path {
			return index
		}
	}
	return -1
}

type parityControlledRequest struct {
	from, to string
	ctx      context.Context
	response chan parityControlledResponse
}

type parityControlledResponse struct {
	files []repository.CommitFile
	err   error
}

type parityControlledSession struct {
	fakeSession
	requests     chan *parityControlledRequest
	finished     chan error
	ignoreCancel bool
}

func (s *parityControlledSession) CompareFiles(ctx context.Context, from, to string, _ repository.DiffOptions) ([]repository.CommitFile, error) {
	request := &parityControlledRequest{
		from: from, to: to, ctx: ctx,
		response: make(chan parityControlledResponse, 1),
	}
	s.requests <- request
	if s.ignoreCancel {
		response := <-request.response
		s.finished <- response.err
		return response.files, response.err
	}
	select {
	case response := <-request.response:
		s.finished <- response.err
		return response.files, response.err
	case <-ctx.Done():
		s.finished <- ctx.Err()
		return nil, ctx.Err()
	}
}

func nextParityControlledRequest(t *testing.T, requests <-chan *parityControlledRequest) *parityControlledRequest {
	t.Helper()
	select {
	case request := <-requests:
		return request
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for a comparison read")
		return nil
	}
}

func TestParityCompareDropsStaleWindowReadsAndCancelsOnClose(t *testing.T) {
	t.Run("stale result", func(t *testing.T) {
		h := menuTestApp(t)
		session := &parityControlledSession{
			fakeSession:  h.app.session.(fakeSession),
			requests:     make(chan *parityControlledRequest, 4),
			finished:     make(chan error, 4),
			ignoreCancel: true,
		}
		h.app.session = session
		factory := &parityCompareWindowFactory{}
		h.app.compare.windowFactory = factory.open
		h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
		h.refresh()
		window := factory.last(t)
		host := h.app.compare.window
		host.setDraftFrom("main")
		host.setDraftTo("feature")
		host.begin()
		first := nextParityControlledRequest(t, session.requests)
		host.swap()
		second := nextParityControlledRequest(t, session.requests)
		if first.from != "main" || first.to != "feature" || second.from != "feature" || second.to != "main" {
			t.Fatal("swapped comparison did not replace the refs")
		}
		second.response <- parityControlledResponse{files: []repository.CommitFile{{Path: "new-result.txt", Status: "M"}}}
		waitParityCompareWindow(t, window, nil, "the replacement comparison", func() bool {
			return len(host.state.files) == 1 && host.state.files[0].Path == "new-result.txt"
		})
		first.response <- parityControlledResponse{files: []repository.CommitFile{{Path: "outdated-result.txt", Status: "M"}}}
		select {
		case <-session.finished:
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for the outdated comparison read")
		}
		select {
		case <-window.ready:
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for the outdated comparison update")
		}
		window.runPending()
		if len(host.state.files) != 1 || host.state.files[0].Path != "new-result.txt" {
			t.Fatal("an outdated window read replaced current files")
		}
	})

	t.Run("close cancels", func(t *testing.T) {
		h := menuTestApp(t)
		selected, diff := h.app.selectedFile, h.app.diffState
		session := &parityControlledSession{
			fakeSession: h.app.session.(fakeSession),
			requests:    make(chan *parityControlledRequest, 4),
			finished:    make(chan error, 4),
		}
		h.app.session = session
		factory := &parityCompareWindowFactory{}
		h.app.compare.windowFactory = factory.open
		h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
		h.refresh()
		window := factory.last(t)
		host := h.app.compare.window
		host.setDraftFrom("main")
		host.setDraftTo("feature")
		host.begin()
		request := nextParityControlledRequest(t, session.requests)
		h.app.closeCompare()
		if h.app.compare.window != nil || !host.closed {
			t.Fatal("closing Compare did not retire the window host")
		}
		if h.app.selectedFile != selected || h.app.diffState != diff {
			t.Fatal("closing Compare changed the main selection or diff")
		}
		select {
		case err := <-session.finished:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("comparison read finished with %v, want cancellation", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("closing Compare did not cancel the in-flight read")
		}
		if !errors.Is(request.ctx.Err(), context.Canceled) {
			t.Fatal("comparison request context remained live after close")
		}
		window.runPending()
		if len(host.state.files) != 0 || host.state.filesLoading {
			t.Fatal("a late result changed the closed comparison")
		}
	})
}
