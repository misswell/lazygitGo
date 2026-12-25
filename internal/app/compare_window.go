package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
)

const (
	compareWindowSizeInset               = 100
	compareWindowCompactWidth            = 760
	compareWindowFileListWidth   float32 = 250
	compareWindowFileTreeScope           = "compare-window"
	compareWindowCommitTreeScope         = "compare-window-commit"
)

var errCompareReadUnavailable = errors.New("comparison read is unavailable")

// compareWindowSpec is the native window shape requested for Compare. Width
// and Height already account for the parent window and its minimum size.
type compareWindowSpec struct {
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	Parent              *mygo.Window
}

// compareWindow is the narrow window seam Compare needs. It keeps the
// comparison's own view and updates independent from the main shell.
type compareWindow interface {
	Update(func())
	Close()
	Focus()
	Size() (int, int)
	SetSize(int, int)
	OnClosed(func())
	NativeWindow() *mygo.Window
}

type compareWindowFactory func(compareWindowSpec, func()) (compareWindow, error)

type mygoCompareWindow struct {
	win *mygo.Window
}

func newNativeCompareWindow(spec compareWindowSpec, view func()) (compareWindow, error) {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:     spec.Title,
		Width:     spec.Width,
		Height:    spec.Height,
		MinWidth:  spec.MinWidth,
		MinHeight: spec.MinHeight,
		Parent:    spec.Parent,
		Content:   ui.View(view),
	})
	return &mygoCompareWindow{win: win}, nil
}

func (w *mygoCompareWindow) Update(fn func()) {
	if fn == nil {
		return
	}
	w.win.Update(func() {
		defer recoverBackgroundLog()
		fn()
	})
}

func (w *mygoCompareWindow) Close() {
	if w != nil && w.win != nil {
		w.win.Close()
	}
}

func (w *mygoCompareWindow) Focus() {
	if w == nil || w.win == nil {
		return
	}
	w.win.Show()
	w.win.Focus()
}

func (w *mygoCompareWindow) Size() (int, int) {
	if w == nil || w.win == nil {
		return 0, 0
	}
	return w.win.Size()
}

func (w *mygoCompareWindow) SetSize(width, height int) {
	if w != nil && w.win != nil {
		w.win.SetSize(width, height)
	}
}

func (w *mygoCompareWindow) OnClosed(fn func()) {
	if w == nil || w.win == nil || fn == nil {
		return
	}
	w.win.OnClosed(func() {
		defer recoverBackgroundLog()
		fn()
	})
}

func (w *mygoCompareWindow) NativeWindow() *mygo.Window {
	if w == nil {
		return nil
	}
	return w.win
}

// compareReadCapability holds only the reads a comparison window may call.
// It deliberately stores method values rather than the repository session, so
// the child cannot type-assert its way back into working-tree or history
// mutations.
type compareReadCapability struct {
	compareCommits    func(context.Context, string, string, int) (repository.CommitComparison, error)
	compareFiles      func(context.Context, string, string, repository.DiffOptions) ([]repository.CommitFile, error)
	compareFileDiff   func(context.Context, string, string, repository.CommitFile, repository.DiffOptions) (repository.Diff, error)
	compareDiff       func(context.Context, string, string, repository.DiffOptions) (repository.Diff, error)
	writeComparePatch func(context.Context, string, string, io.Writer) error
	commitFiles       func(context.Context, repository.Commit) ([]repository.CommitFile, error)
	commitFileDiff    func(context.Context, repository.Commit, repository.CommitFile, repository.DiffOptions) (repository.Diff, error)
	commitFilePatch   func(context.Context, repository.Commit, repository.CommitFile) (string, error)
	commitMessage     func(context.Context, repository.Commit) (repository.CommitMessage, error)
	checkMerge        func(context.Context, string, string) (repository.MergeCheck, error)
	mergeCheckFile    func(context.Context, string, string) (string, error)
	media             func(context.Context, repository.MediaRequest) (repository.MediaPair, error)
}

type compareMediaReadSession interface {
	Media(context.Context, repository.MediaRequest) (repository.MediaPair, error)
}

func newCompareReadCapability(session repository.Session) compareReadCapability {
	var read compareReadCapability
	if session == nil {
		return read
	}
	if history, ok := session.(repository.HistorySession); ok {
		read.compareFiles = history.CompareFiles
		read.compareFileDiff = history.CompareFileDiff
		read.compareDiff = history.CompareDiff
		read.commitFiles = history.CommitFiles
		read.commitFileDiff = history.CommitFileDiff
		read.commitFilePatch = history.CommitFilePatch
		read.commitMessage = history.CommitMessage
	}
	if comparer, ok := session.(commitComparisonSession); ok {
		read.compareCommits = comparer.CompareCommits
	}
	if checker, ok := session.(mergeCheckSession); ok {
		read.checkMerge = checker.CheckMerge
		read.mergeCheckFile = checker.MergeCheckFile
	}
	if media, ok := session.(compareMediaReadSession); ok {
		read.media = media.Media
	}
	if writer, ok := session.(comparePatchWriter); ok {
		read.writeComparePatch = writer.WriteComparePatch
	}
	return read
}

func (r compareReadCapability) CompareCommits(ctx context.Context, from, to string, limit int) (repository.CommitComparison, error) {
	if r.compareCommits == nil {
		return repository.CommitComparison{}, errCompareReadUnavailable
	}
	return r.compareCommits(ctx, from, to, limit)
}

func (r compareReadCapability) CompareFiles(ctx context.Context, from, to string, options repository.DiffOptions) ([]repository.CommitFile, error) {
	if r.compareFiles == nil {
		return nil, errCompareReadUnavailable
	}
	return r.compareFiles(ctx, from, to, options)
}

func (r compareReadCapability) CompareFileDiff(ctx context.Context, from, to string, file repository.CommitFile, options repository.DiffOptions) (repository.Diff, error) {
	if r.compareFileDiff == nil {
		return repository.Diff{}, errCompareReadUnavailable
	}
	return r.compareFileDiff(ctx, from, to, file, options)
}

func (r compareReadCapability) CompareDiff(ctx context.Context, from, to string, options repository.DiffOptions) (repository.Diff, error) {
	if r.compareDiff == nil {
		return repository.Diff{}, errCompareReadUnavailable
	}
	return r.compareDiff(ctx, from, to, options)
}

func (r compareReadCapability) WriteComparePatch(ctx context.Context, from, to string, out io.Writer) error {
	if r.writeComparePatch == nil {
		return errCompareReadUnavailable
	}
	return r.writeComparePatch(ctx, from, to, out)
}

func (r compareReadCapability) CommitFiles(ctx context.Context, commit repository.Commit) ([]repository.CommitFile, error) {
	if r.commitFiles == nil {
		return nil, errCompareReadUnavailable
	}
	return r.commitFiles(ctx, commit)
}

func (r compareReadCapability) CommitFileDiff(ctx context.Context, commit repository.Commit, file repository.CommitFile, options repository.DiffOptions) (repository.Diff, error) {
	if r.commitFileDiff == nil {
		return repository.Diff{}, errCompareReadUnavailable
	}
	return r.commitFileDiff(ctx, commit, file, options)
}

func (r compareReadCapability) CommitFilePatch(ctx context.Context, commit repository.Commit, file repository.CommitFile) (string, error) {
	if r.commitFilePatch == nil {
		return "", errCompareReadUnavailable
	}
	return r.commitFilePatch(ctx, commit, file)
}

func (r compareReadCapability) CommitMessage(ctx context.Context, commit repository.Commit) (repository.CommitMessage, error) {
	if r.commitMessage == nil {
		return repository.CommitMessage{}, errCompareReadUnavailable
	}
	return r.commitMessage(ctx, commit)
}

func (r compareReadCapability) CheckMerge(ctx context.Context, base, compare string) (repository.MergeCheck, error) {
	if r.checkMerge == nil {
		return repository.MergeCheck{}, repository.ErrMergeCheckUnsupported
	}
	return r.checkMerge(ctx, base, compare)
}

func (r compareReadCapability) MergeCheckFile(ctx context.Context, tree, path string) (string, error) {
	if r.mergeCheckFile == nil {
		return "", errCompareReadUnavailable
	}
	return r.mergeCheckFile(ctx, tree, path)
}

func (r compareReadCapability) Media(ctx context.Context, request repository.MediaRequest) (repository.MediaPair, error) {
	if r.media == nil {
		return repository.MediaPair{}, errCompareReadUnavailable
	}
	return r.media(ctx, request)
}

type compareDraft struct {
	from, to, context string
	options           repository.DiffOptions
	mode              compareMode
}

type compareWindowState struct {
	from, to, context string
	options           repository.DiffOptions
	mode              compareMode
	tab               compareTab

	appliedFrom    string
	appliedTo      string
	appliedBase    string
	appliedOptions repository.DiffOptions

	commits   compareCommitsState
	conflicts compareConflictsState

	files        []repository.CommitFile
	filesLoading bool
	filesError   string
	ambiguous    *repository.AmbiguousRevisionError

	fileSearch    string
	fileTree      bool
	collapsedDirs map[string]bool
	fileRows      []fileTreeRow
	selected      int
	selectedRow   int

	diffKey     string
	diffPatch   string
	diffState   *editor.DiffState
	diffLoading bool
	diffError   string
	diffNotice  string
	diffSeq     uint64
	token       uint64

	wholeDiffLoading bool
	wholeDiff        bool
	diffSplit        bool
	diffWrap         bool
	diffConnectors   bool
	diffMoved        bool
	listCollapsed    bool
	maxDiff          bool

	notice string
}

type compareWindowHost struct {
	backend compareWindow
	view    func()
	reader  compareReadCapability

	repoGeneration uint64
	repoRoot       string
	repoPath       string
	repoLocation   string
	isRemote       bool
	settings       appSettings
	lightTheme     *ui.Theme
	darkTheme      *ui.Theme
	jj             bool
	refChoices     []string
	defaultFrom    string
	defaultTo      string
	fromExample    string
	toExample      string

	ctx    context.Context
	cancel context.CancelFunc

	listCancel        context.CancelFunc
	diffCancel        context.CancelFunc
	commitFilesCancel context.CancelFunc
	commitDiffCancel  context.CancelFunc

	state         compareWindowState
	parentDraft   compareDraft
	handoffArmed  bool
	closed        bool
	commitDiffSeq uint64

	uiRev               *ui.Signal[int]
	resultsRev          *ui.Signal[int]
	listRev             *ui.Signal[int]
	diffRev             *ui.Signal[int]
	fromSig             *ui.Signal[string]
	toSig               *ui.Signal[string]
	searchSig           *ui.Signal[string]
	modeSig             *ui.Signal[int]
	tabSig              *ui.Signal[int]
	conflictViewSig     *ui.Signal[int]
	fileSelection       *ui.Signal[string]
	commitListSelection *ui.Signal[string]
	commitFileSelection *ui.Signal[string]
}

func compareDraftOf(state comparisonState) compareDraft {
	return compareDraft{
		from: state.from, to: state.to, context: state.context,
		options: state.options, mode: state.mode,
	}
}

func compareUsesNativeWindow(a *app) bool {
	if a.state != stateReady || a.session == nil || !a.professionalShellActive() {
		return false
	}
	return a.window != nil || a.compare.windowFactory != nil
}

func (a *app) compareParentWindowSize() (int, int) {
	if a.compare.windowParentSize != nil {
		if width, height := a.compare.windowParentSize(); width > 0 && height > 0 {
			return width, height
		}
	}
	if a.window != nil {
		if width, height := a.window.Size(); width > 0 && height > 0 {
			return width, height
		}
	}
	opts := appWindowOptions(nil)
	return opts.Width, opts.Height
}

func compareWindowDimensions(parentWidth, parentHeight int) (width, height, minWidth, minHeight int) {
	base := appWindowOptions(nil)
	minWidth = max(base.MinWidth-compareWindowSizeInset, 420)
	minHeight = max(base.MinHeight-compareWindowSizeInset, 300)
	if parentWidth <= 0 {
		parentWidth = base.Width
	}
	if parentHeight <= 0 {
		parentHeight = base.Height
	}
	width = max(parentWidth-compareWindowSizeInset, minWidth)
	height = max(parentHeight-compareWindowSizeInset, minHeight)
	return width, height, minWidth, minHeight
}

func compareDefaultRefs(snapshot repository.Snapshot) (from, to string) {
	if len(snapshot.Commits) == 0 {
		return "", ""
	}
	to = "HEAD"
	if len(snapshot.Commits[0].Parents) > 0 {
		from = "HEAD~1"
	}
	return from, to
}

func compareRefChoicesForSnapshot(snapshot repository.Snapshot) []string {
	uses := make(map[string]int, len(snapshot.Branches)+len(snapshot.Tags))
	for _, branch := range snapshot.Branches {
		uses[branch.Name]++
	}
	for _, tag := range snapshot.Tags {
		uses[tag.Name]++
	}
	for _, remote := range snapshot.Remotes {
		for _, branch := range remote.Branches {
			name := branch.RemoteName
			if name == "" {
				name = remote.Name
			}
			uses[name+"/"+branch.Name]++
		}
	}
	prefer := func(ref string) string {
		var short string
		switch {
		case strings.HasPrefix(ref, "refs/heads/"):
			short = strings.TrimPrefix(ref, "refs/heads/")
		case strings.HasPrefix(ref, "refs/remotes/"):
			short = strings.TrimPrefix(ref, "refs/remotes/")
		case strings.HasPrefix(ref, "refs/tags/"):
			short = strings.TrimPrefix(ref, "refs/tags/")
		default:
			return ref
		}
		if short == "" || short == "HEAD" || strings.HasPrefix(short, "-") || uses[short] != 1 {
			return ref
		}
		return short
	}
	choices := make([]string, 0, 2+len(snapshot.Branches)+len(snapshot.Tags))
	seen := make(map[string]bool)
	add := func(ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		choices = append(choices, prefer(ref))
	}
	add("HEAD")
	add("HEAD~1")
	for _, branch := range snapshot.Branches {
		add("refs/heads/" + branch.Name)
	}
	for _, remote := range snapshot.Remotes {
		for _, branch := range remote.Branches {
			name := branch.RemoteName
			if name == "" {
				name = remote.Name
			}
			if name != "" && branch.Name != "" {
				add("refs/remotes/" + name + "/" + branch.Name)
			}
		}
	}
	for _, tag := range snapshot.Tags {
		add("refs/tags/" + tag.Name)
	}
	if len(choices) > 200 {
		choices = choices[:200]
	}
	return choices
}

func filterCompareRefChoices(choices []string, typed string, filtering bool) []string {
	result := append([]string(nil), choices...)
	if filtering {
		needle := strings.ToLower(strings.TrimSpace(typed))
		if needle != "" {
			filtered := result[:0]
			for _, ref := range result {
				if strings.Contains(strings.ToLower(ref), needle) {
					filtered = append(filtered, ref)
				}
			}
			result = filtered
		}
	}
	if len(result) > 200 {
		result = result[:200]
	}
	return result
}

func (a *app) newCompareWindowHost(parentWidth, parentHeight int) (*compareWindowHost, error) {
	width, height, minWidth, minHeight := compareWindowDimensions(parentWidth, parentHeight)
	ctx, cancel := context.WithCancel(a.repositoryWork.Context())
	defaultFrom, defaultTo := compareDefaultRefs(a.snapshot)
	draft := compareDraftOf(a.compare)
	if strings.TrimSpace(draft.from) == "" && strings.TrimSpace(draft.to) == "" {
		draft.from, draft.to = defaultFrom, defaultTo
	}
	if draft.context == "" {
		draft.context = "3"
	}
	if draft.mode < compareModeBranch || draft.mode > compareModeConflicts {
		draft.mode = compareModeBranch
	}
	fromExample, toExample := "main or HEAD~1", "feature or HEAD"
	jj := a.jjMode()
	if jj {
		fromExample, toExample = "main or @-", "feature or @"
	}
	locations := ""
	if a.location != (workspace.Location{}) {
		locations = a.location.String()
	}
	h := &compareWindowHost{
		reader:         newCompareReadCapability(a.session),
		repoGeneration: a.generation,
		repoRoot:       a.snapshot.Root,
		repoPath:       a.path,
		repoLocation:   locations,
		isRemote:       a.location.IsRemote(),
		settings:       a.settings,
		jj:             jj,
		refChoices:     compareRefChoicesForSnapshot(a.snapshot),
		defaultFrom:    defaultFrom,
		defaultTo:      defaultTo,
		fromExample:    fromExample,
		toExample:      toExample,
		ctx:            ctx,
		cancel:         cancel,
		parentDraft:    compareDraftOf(a.compare),
		handoffArmed:   true,
		state: compareWindowState{
			from: draft.from, to: draft.to, context: draft.context,
			options: draft.options, mode: draft.mode, tab: compareTabFiles,
			selected: -1, selectedRow: -1,
			collapsedDirs:  map[string]bool{},
			fileTree:       a.fileTreeMode,
			diffSplit:      a.diffSplit,
			diffWrap:       a.diffWrap,
			diffConnectors: diffConnectors.Load(),
			diffMoved:      diffMovedLines.Load(),
			wholeDiff:      a.diffWholeFile,
		},
	}
	h.setThemeSettings()
	h.resetCommitState()
	h.fromSig = ui.NewSignal(h.state.from)
	h.toSig = ui.NewSignal(h.state.to)
	h.searchSig = ui.NewSignal(h.state.fileSearch)
	h.modeSig = ui.NewSignal(int(h.state.mode))
	h.tabSig = ui.NewSignal(int(h.state.tab))
	h.conflictViewSig = ui.NewSignal(int(h.state.conflicts.view))
	h.fileSelection = ui.NewSignal("")
	h.commitListSelection = ui.NewSignal("")
	h.commitFileSelection = ui.NewSignal("")
	h.uiRev = ui.NewSignal(0)
	h.resultsRev = ui.NewSignal(0)
	h.listRev = ui.NewSignal(0)
	h.diffRev = ui.NewSignal(0)
	h.view = h.render
	factory := a.compare.windowFactory
	if factory == nil {
		factory = newNativeCompareWindow
	}
	backend, err := factory(compareWindowSpec{
		Title: h.text("Compare refs"), Width: width, Height: height,
		MinWidth: minWidth, MinHeight: minHeight, Parent: a.window,
	}, h.view)
	if err != nil {
		cancel()
		return nil, err
	}
	h.backend = backend
	h.closed = false
	return h, nil
}

func (h *compareWindowHost) setThemeSettings() {
	h.lightTheme = themeForSettingsCached(h.settings, false)
	h.darkTheme = themeForSettingsCached(h.settings, true)
}

// refreshSnapshot adopts a fresh read-only snapshot for the same repository.
// The window keeps its own results and requests; resetControls cancels and
// clears them when the repository refresh completes.
func (h *compareWindowHost) refreshSnapshot(a *app) {
	if h == nil || h.closed || a == nil {
		return
	}
	h.reader = newCompareReadCapability(a.session)
	h.settings = a.settings
	h.setThemeSettings()
	h.jj = a.jjMode()
	h.refChoices = compareRefChoicesForSnapshot(a.snapshot)
	h.defaultFrom, h.defaultTo = compareDefaultRefs(a.snapshot)
	if h.jj {
		h.fromExample, h.toExample = "main or @-", "feature or @"
	} else {
		h.fromExample, h.toExample = "main or HEAD~1", "feature or HEAD"
	}
	h.publishHeader()
}

func (a *app) openCompareWindow() bool {
	if h := a.compare.window; h != nil {
		if !h.closed && h.matchesRepository(a) {
			h.handoffArmed = true
			h.parentDraft = compareDraftOf(a.compare)
			h.focus()
			return true
		}
		a.closeCompareWindow()
	}
	parentWidth, parentHeight := a.compareParentWindowSize()
	h, err := a.newCompareWindowHost(parentWidth, parentHeight)
	if err != nil {
		return false
	}
	a.compare.window = h
	h.backend.OnClosed(func() {
		a.compareWindowClosed(h)
	})
	h.focus()
	return true
}

func (a *app) closeCompareWindow() {
	h := a.compare.window
	a.compare.window = nil
	if h != nil {
		h.requestClose()
	}
}

func (a *app) compareWindowClosed(h *compareWindowHost) {
	h.invalidate()
	if a.compare.window == h {
		a.compare.window = nil
	}
}

func (h *compareWindowHost) matchesRepository(a *app) bool {
	if a.state != stateReady || a.session == nil || a.snapshot.Root == "" {
		return false
	}
	location := ""
	if a.location != (workspace.Location{}) {
		location = a.location.String()
	}
	return a.generation == h.repoGeneration && a.snapshot.Root == h.repoRoot &&
		a.path == h.repoPath && location == h.repoLocation
}

func (h *compareWindowHost) focus() {
	if h != nil && h.backend != nil && !h.closed {
		h.backend.Focus()
	}
}

func (h *compareWindowHost) cancelWork() {
	if h.listCancel != nil {
		h.listCancel()
		h.listCancel = nil
	}
	if h.diffCancel != nil {
		h.diffCancel()
		h.diffCancel = nil
	}
	if h.commitFilesCancel != nil {
		h.commitFilesCancel()
		h.commitFilesCancel = nil
	}
	if h.commitDiffCancel != nil {
		h.commitDiffCancel()
		h.commitDiffCancel = nil
	}
}

func (h *compareWindowHost) invalidate() {
	if h.closed {
		return
	}
	h.closed = true
	if h.cancel != nil {
		h.cancel()
	}
	h.cancelWork()
	h.state.token++
	h.state.diffSeq++
	h.commitDiffSeq++
	h.state.commits.token++
	if h.state.commits.message.cancel != nil {
		h.state.commits.message.cancel()
		h.state.commits.message.cancel = nil
	}
	h.state.commits.message.generation++
	h.state.filesLoading = false
	h.state.diffLoading = false
	h.state.wholeDiffLoading = false
	h.state.commits.filesLoading = false
	h.state.commits.diffLoading = false
}

func (h *compareWindowHost) requestClose() {
	if h == nil {
		return
	}
	h.invalidate()
	if h.backend != nil {
		h.backend.Close()
	}
}

func (h *compareWindowHost) post(fn func()) {
	if h == nil || h.backend == nil {
		return
	}
	h.backend.Update(fn)
}

func bumpCompareSignal(signal *ui.Signal[int]) {
	if signal != nil {
		signal.Set(signal.Peek() + 1)
	}
}

func (h *compareWindowHost) publishHeader() {
	bumpCompareSignal(h.uiRev)
}

func (h *compareWindowHost) publishList() {
	h.syncSelectionSignals()
	bumpCompareSignal(h.uiRev)
	bumpCompareSignal(h.listRev)
}

func (h *compareWindowHost) publishDiff() {
	h.syncSelectionSignals()
	bumpCompareSignal(h.uiRev)
	bumpCompareSignal(h.diffRev)
}

func (h *compareWindowHost) publishResults() {
	h.syncSelectionSignals()
	bumpCompareSignal(h.uiRev)
	bumpCompareSignal(h.resultsRev)
	bumpCompareSignal(h.listRev)
	bumpCompareSignal(h.diffRev)
}

func compareLive[T any](h *compareWindowHost, fn func() T) func() T {
	return func() T {
		h.uiRev.Get()
		return fn()
	}
}

func (h *compareWindowHost) liveBool(fn func() bool) func() bool {
	return compareLive(h, fn)
}

func (h *compareWindowHost) syncDraftSignals() {
	if h.fromSig != nil && h.fromSig.Peek() != h.state.from {
		h.fromSig.Set(h.state.from)
	}
	if h.toSig != nil && h.toSig.Peek() != h.state.to {
		h.toSig.Set(h.state.to)
	}
	if h.searchSig != nil && h.searchSig.Peek() != h.state.fileSearch {
		h.searchSig.Set(h.state.fileSearch)
	}
	if h.modeSig != nil && h.modeSig.Peek() != int(h.state.mode) {
		h.modeSig.Set(int(h.state.mode))
	}
	if h.tabSig != nil && h.tabSig.Peek() != int(h.state.tab) {
		h.tabSig.Set(int(h.state.tab))
	}
	if h.conflictViewSig != nil && h.conflictViewSig.Peek() != int(h.state.conflicts.view) {
		h.conflictViewSig.Set(int(h.state.conflicts.view))
	}
}

func (h *compareWindowHost) applyParentDraft(draft compareDraft) {
	if strings.TrimSpace(draft.from) != "" || strings.TrimSpace(draft.to) != "" {
		h.state.from, h.state.to = draft.from, draft.to
	}
	if draft.context != "" {
		h.state.context = draft.context
	}
	h.state.options = draft.options
	if draft.mode >= compareModeBranch && draft.mode <= compareModeConflicts {
		h.state.mode = draft.mode
	}
	h.syncDraftSignals()
	h.publishHeader()
}

func (h *compareWindowHost) resetCommitState() {
	old := h.state.commits
	if old.message.cancel != nil {
		old.message.cancel()
	}
	state := compareCommitsState{
		selectedFileRow: -1, selectedFile: -1,
		filesHeight: old.filesHeight, filesWidth: old.filesWidth, filesCollapsed: old.filesCollapsed,
		token: old.token + 1,
	}
	if state.filesHeight <= 0 {
		state.filesHeight = 150
	}
	if state.filesWidth <= 0 {
		state.filesWidth = 300
	}
	state.message.generation = old.message.generation + 1
	h.state.commits = state
	h.commitDiffSeq++
	if h.commitFilesCancel != nil {
		h.commitFilesCancel()
		h.commitFilesCancel = nil
	}
	if h.commitDiffCancel != nil {
		h.commitDiffCancel()
		h.commitDiffCancel = nil
	}
}

func (h *compareWindowHost) clearFileDiff() {
	if h.diffCancel != nil {
		h.diffCancel()
		h.diffCancel = nil
	}
	h.state.diffSeq++
	h.state.diffKey = ""
	h.state.diffPatch = ""
	h.state.diffState = nil
	h.state.diffLoading = false
	h.state.diffError = ""
	h.state.diffNotice = ""
	h.state.conflicts.hunks = 0
}

func (h *compareWindowHost) resetCommitDiff() {
	if h.commitDiffCancel != nil {
		h.commitDiffCancel()
		h.commitDiffCancel = nil
	}
	h.commitDiffSeq++
	state := &h.state.commits
	state.diffHash, state.diffPath, state.diffPatch = "", "", ""
	state.diffState, state.diffMedia = nil, nil
	state.diffLoading = false
	state.diffError = ""
}

func (h *compareWindowHost) clearCommitDetail() {
	h.resetCommitDiff()
	state := &h.state.commits
	state.token++
	if h.commitFilesCancel != nil {
		h.commitFilesCancel()
		h.commitFilesCancel = nil
	}
	if state.message.cancel != nil {
		state.message.cancel()
		state.message.cancel = nil
	}
	state.message.generation++
	state.message.hash = ""
	state.message.message = repository.CommitMessage{}
	state.message.loading = false
	state.message.error = ""
	state.filesHash = ""
	state.files = nil
	state.fileRows = nil
	state.filesLoading = false
	state.filesError = ""
	state.selectedFileRow, state.selectedFile = -1, -1
}

func (h *compareWindowHost) invalidateAppliedResults() {
	if h.listCancel != nil {
		h.listCancel()
		h.listCancel = nil
	}
	h.state.token++
	h.state.appliedFrom, h.state.appliedTo, h.state.appliedBase = "", "", ""
	h.state.appliedOptions = repository.DiffOptions{}
	h.state.files = nil
	h.state.filesLoading = false
	h.state.filesError = ""
	h.state.ambiguous = nil
	h.state.selected, h.state.selectedRow = -1, -1
	h.state.fileRows = nil
	h.state.conflicts = compareConflictsState{}
	h.clearFileDiff()
	h.resetCommitState()
	h.syncDraftSignals()
	h.publishResults()
}

func (h *compareWindowHost) draftEdited() {
	if h.state.appliedFrom != "" &&
		(strings.TrimSpace(h.state.from) != h.state.appliedFrom ||
			strings.TrimSpace(h.state.to) != h.state.appliedTo) {
		h.invalidateAppliedResults()
		return
	}
	h.publishHeader()
}

func (h *compareWindowHost) resetControls() {
	if h.closed {
		return
	}
	h.cancelWork()
	h.state.token++
	h.state.from, h.state.to = h.defaultFrom, h.defaultTo
	h.state.context = "3"
	h.state.options = repository.DiffOptions{ContextLines: 3}
	h.state.appliedFrom, h.state.appliedTo, h.state.appliedBase = "", "", ""
	h.state.appliedOptions = repository.DiffOptions{}
	h.state.files = nil
	h.state.filesLoading = false
	h.state.filesError = ""
	h.state.ambiguous = nil
	h.state.fileSearch = ""
	h.state.fileRows = nil
	h.state.selected, h.state.selectedRow = -1, -1
	h.state.collapsedDirs = map[string]bool{}
	h.state.conflicts = compareConflictsState{}
	h.state.wholeDiffLoading = false
	h.state.notice = ""
	h.clearFileDiff()
	h.resetCommitState()
	h.syncDraftSignals()
	h.publishResults()
}

func (h *compareWindowHost) begin() {
	if h.closed || h.state.filesLoading {
		return
	}
	from, to := strings.TrimSpace(h.state.from), strings.TrimSpace(h.state.to)
	if from == "" || to == "" {
		h.state.filesError = h.text("Choose both refs to compare.")
		h.publishResults()
		return
	}
	contextLines, err := strconv.Atoi(strings.TrimSpace(h.state.context))
	if err != nil || contextLines < 0 {
		h.state.filesError = h.text("Choose a valid diff context.")
		h.publishResults()
		return
	}
	options := repository.DiffOptions{
		IgnoreWhitespace: h.state.options.IgnoreWhitespace,
		ContextLines:     contextLines,
	}
	if h.listCancel != nil {
		h.listCancel()
		h.listCancel = nil
	}
	if h.diffCancel != nil {
		h.diffCancel()
		h.diffCancel = nil
	}
	h.state.from, h.state.to = from, to
	h.state.options = options
	h.state.appliedFrom, h.state.appliedTo = from, to
	h.state.appliedOptions = options
	h.state.appliedBase = ""
	h.state.files = nil
	h.state.filesError = ""
	h.state.ambiguous = nil
	h.state.selected, h.state.selectedRow = -1, -1
	h.state.fileRows = nil
	h.state.conflicts = compareConflictsState{}
	h.state.wholeDiffLoading = false
	h.state.notice = ""
	h.clearFileDiff()
	h.resetCommitState()
	h.state.token++
	h.state.filesLoading = true
	h.syncDraftSignals()
	h.publishResults()

	token := h.state.token
	mode := h.state.mode
	ctx, cancel := context.WithCancel(h.ctx)
	h.listCancel = cancel
	if mode == compareModeConflicts {
		h.startConflictCheck(ctx, token, from, to)
		return
	}
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		var comparison repository.CommitComparison
		haveCommits := false
		if read.compareCommits != nil {
			if result, commitErr := read.CompareCommits(ctx, from, to, repository.CompareCommitsLimit); commitErr == nil {
				comparison, haveCommits = result, true
			}
		}
		base := from
		if mode == compareModeBranch && haveCommits && comparison.MergeBase != "" {
			base = comparison.MergeBase
		}
		files, err := read.CompareFiles(ctx, base, to, options)
		h.post(func() {
			if h.closed || token != h.state.token {
				return
			}
			h.state.filesLoading = false
			if err != nil {
				h.state.filesError = safeError(err)
				errors.As(err, &h.state.ambiguous)
				h.publishResults()
				return
			}
			if files == nil {
				files = []repository.CommitFile{}
			}
			h.state.files = files
			if base != from {
				h.state.appliedBase = base
			}
			if haveCommits {
				h.setCompareCommits(comparison)
			}
			h.rebuildFileRows()
			h.syncDraftSignals()
			h.publishResults()
			if h.effectiveTab() == compareTabFiles {
				h.requestFileDiff()
			} else if h.commitsAvailable() {
				h.ensureCommitReads()
			}
		})
	}()
}

func (h *compareWindowHost) startConflictCheck(ctx context.Context, token uint64, from, to string) {
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		var check repository.MergeCheck
		var err error
		if read.checkMerge != nil {
			check, err = read.CheckMerge(ctx, from, to)
		} else {
			err = repository.ErrMergeCheckUnsupported
		}
		h.post(func() {
			if h.closed || token != h.state.token {
				return
			}
			h.state.filesLoading = false
			switch {
			case errors.Is(err, repository.ErrMergeCheckUnsupported):
				h.state.conflicts.err = h.text("This Git cannot check a merge without doing it; Git 2.38 or newer is needed.")
			case err != nil:
				h.state.conflicts.err = safeError(err)
			default:
				h.state.conflicts.check = check
				files := make([]repository.CommitFile, len(check.Conflicts))
				for index, conflict := range check.Conflicts {
					files[index] = repository.CommitFile{Path: conflict.Path, Status: "M"}
				}
				h.state.files = files
				h.state.selected, h.state.selectedRow = -1, -1
				h.rebuildFileRows()
			}
			h.publishResults()
			if h.state.conflicts.err == "" && h.state.selected >= 0 {
				h.requestFileDiff()
			}
		})
	}()
}

func (h *compareWindowHost) refreshApplied() {
	if h.closed || (h.state.appliedFrom == "" && !h.state.filesLoading) {
		return
	}
	if h.state.filesLoading {
		h.state.filesLoading = false
	}
	h.begin()
}

func (h *compareWindowHost) swap() {
	if h.closed {
		return
	}
	h.state.from, h.state.to = h.state.to, h.state.from
	h.syncDraftSignals()
	if h.state.appliedFrom != "" || h.state.filesLoading {
		if h.state.filesLoading {
			h.state.filesLoading = false
		}
		h.begin()
		return
	}
	h.publishHeader()
}

func (h *compareWindowHost) setDraftFrom(value string) {
	if h.state.from == value {
		return
	}
	h.state.from = value
	h.draftEdited()
}

func (h *compareWindowHost) setDraftTo(value string) {
	if h.state.to == value {
		return
	}
	h.state.to = value
	h.draftEdited()
}

func (h *compareWindowHost) setMode(mode compareMode) {
	if mode < compareModeBranch || mode > compareModeConflicts || h.state.mode == mode {
		return
	}
	h.state.mode = mode
	h.handoffArmed = false
	if h.state.appliedFrom != "" || h.state.filesLoading {
		if h.state.filesLoading {
			h.state.filesLoading = false
		}
		h.begin()
		return
	}
	h.publishHeader()
	h.publishResults()
}

func (h *compareWindowHost) setContextLines(lines int) {
	if lines < 0 {
		return
	}
	value := strconv.Itoa(lines)
	if h.state.context == value {
		return
	}
	h.state.context = value
	h.handoffArmed = false
	if h.state.appliedFrom != "" || h.state.filesLoading {
		if h.state.filesLoading {
			h.state.filesLoading = false
		}
		h.begin()
		return
	}
	h.publishHeader()
}

func (h *compareWindowHost) setFileSearch(query string) {
	if h.state.fileSearch == query {
		return
	}
	h.state.fileSearch = query
	changed := h.rebuildFileRows()
	h.publishList()
	if changed {
		h.clearFileDiff()
		h.publishDiff()
	}
	if h.state.selected >= 0 && h.state.diffKey == "" && !h.state.diffLoading {
		h.requestFileDiff()
	}
}

func (h *compareWindowHost) rebuildFileRows() bool {
	state := &h.state
	previous := state.selected
	oldDir := selectedFileTreeDirectory(state.fileRows, state.selectedRow)
	visible := filteredSourceRows(len(state.files), state.fileSearch, func(index int) string {
		file := state.files[index]
		return file.Path + "\n" + file.PreviousPath
	})
	if len(visible) > 0 && state.selected < 0 {
		state.selected = visible[0]
	}
	paths := make([]string, len(visible))
	for index, source := range visible {
		paths[index] = state.files[source].Path
	}
	if state.collapsedDirs == nil {
		state.collapsedDirs = map[string]bool{}
	}
	rows := buildFileTreeRows(paths, state.fileTree, state.collapsedDirs, compareWindowFileTreeScope)
	for index := range rows {
		if !rows[index].isDirectory() {
			rows[index].source = visible[rows[index].source]
		}
	}
	all := make([]string, len(state.files))
	for index, file := range state.files {
		all[index] = file.Path
	}
	keepFileTreeRow(rows, all, func(source int) bool { return slices.Contains(visible, source) },
		oldDir, &state.selectedRow, &state.selected)
	if state.selected < 0 && len(visible) > 0 {
		selectFileTreeRow(rows, firstFileTreeFile(rows), &state.selectedRow, &state.selected)
	}
	normalizeFileTreeRow(rows, &state.selectedRow, &state.selected)
	state.fileRows = rows
	changed := state.selected != previous
	if changed {
		h.clearFileDiff()
	}
	return changed
}

func (h *compareWindowHost) activateFileRow(row int) {
	state := &h.state
	if row < 0 || row >= len(state.fileRows) {
		return
	}
	item := state.fileRows[row]
	if item.isDirectory() {
		state.selectedRow = row
		oldDir := item.path
		if state.collapsedDirs == nil {
			state.collapsedDirs = map[string]bool{}
		}
		key := fileTreeCollapseKey(compareWindowFileTreeScope, oldDir)
		state.collapsedDirs[key] = !state.collapsedDirs[key]
		_ = h.rebuildFileRows()
		h.publishList()
		return
	}
	previous := state.selected
	chooseFileTreeRow(state.fileRows, row, &state.selectedRow, &state.selected)
	if state.selected != previous || state.selected < 0 {
		h.clearFileDiff()
		h.publishList()
		h.publishDiff()
		if state.selected >= 0 {
			h.requestFileDiff()
		}
		return
	}
	h.publishList()
}

func (h *compareWindowHost) toggleFileTree() {
	h.state.fileTree = !h.state.fileTree
	h.state.selectedRow = -1
	_ = h.rebuildFileRows()
	if h.state.commits.filesHash != "" || len(h.state.commits.files) > 0 {
		h.rebuildCommitFileRows()
	}
	h.publishList()
	h.publishDiff()
}

func (h *compareWindowHost) requestFileDiff() {
	state := &h.state
	if h.closed || state.filesLoading || state.filesError != "" ||
		state.selected < 0 || state.selected >= len(state.files) {
		return
	}
	if h.effectiveTab() != compareTabFiles && state.mode != compareModeConflicts {
		return
	}
	file := state.files[state.selected]
	key := file.Path
	if state.diffKey == key {
		return
	}
	h.startFileDiff(key, file)
}

func (h *compareWindowHost) retryFileDiff() {
	h.clearFileDiff()
	h.publishDiff()
	h.requestFileDiff()
}

func (h *compareWindowHost) startFileDiff(key string, file repository.CommitFile) {
	if h.diffCancel != nil {
		h.diffCancel()
		h.diffCancel = nil
	}
	state := &h.state
	state.diffSeq++
	seq := state.diffSeq
	token := state.token
	state.diffKey = key
	state.diffPatch = ""
	state.diffState = nil
	state.diffLoading = true
	state.diffError = ""
	state.diffNotice = ""
	h.publishDiff()

	mode := state.mode
	view := state.conflicts.view
	tree := state.conflicts.check.Tree
	from := state.appliedFrom
	if state.appliedBase != "" {
		from = state.appliedBase
	}
	to := state.appliedTo
	options := state.appliedOptions
	whole := state.wholeDiff
	split := state.diffSplit
	wrap := state.diffWrap
	connectors := state.diffConnectors
	moved := state.diffMoved
	ctx, cancel := context.WithCancel(h.ctx)
	h.diffCancel = cancel
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		if mode == compareModeConflicts && tree != "" && read.mergeCheckFile != nil {
			if text, readErr := read.MergeCheckFile(ctx, tree, file.Path); readErr == nil {
				if sides := newConflictState(file.Path, text, 0); len(sides.regions) > 0 {
					ours, theirs := sides.sidesTexts()
					oursLines, theirsLines, baseLines := sides.sideLineRanges()
					left, right := oursLines, theirsLines
					switch view {
					case conflictViewBaseOurs:
						ours, theirs = sides.baseText(), ours
						left, right = baseLines, oursLines
					case conflictViewBaseTheirs:
						ours = sides.baseText()
						left, right = baseLines, theirsLines
					}
					layout := editor.DiffUnified
					if split {
						layout = editor.DiffSplit
					}
					diffState := &editor.DiffState{
						BracketColors: true, ContextLines: 3, Inline: editor.DiffInlineWordAlt, NoCaretFind: true,
						Indicators: editor.DiffClassic, Layout: layout, Wrap: wrap,
						Old: editor.NewBuffer(ours), New: editor.NewBuffer(theirs), Connectors: connectors,
					}
					for _, span := range left {
						diffState.Flagged = append(diffState.Flagged, editor.DiffFlag{Side: editor.DiffOld, First: span[0], Last: span[1]})
					}
					for _, span := range right {
						diffState.Flagged = append(diffState.Flagged, editor.DiffFlag{Side: editor.DiffNew, First: span[0], Last: span[1]})
					}
					language := editor.LanguageFor(file.Path)
					diffState.Old.SetLanguage(language)
					diffState.New.SetLanguage(language)
					applyCompareMovedNotes(diffState, moved)
					hunks := len(sides.regions)
					h.post(func() {
						if h.closed || token != h.state.token || seq != h.state.diffSeq || h.state.diffKey != key {
							return
						}
						h.state.diffLoading = false
						h.state.diffState = diffState
						h.state.conflicts.hunks = hunks
						h.publishDiff()
					})
					return
				}
			}
		}
		diff, used, tooLarge, err := readWholeDiff(options, whole, func(options repository.DiffOptions) (repository.Diff, error) {
			return read.CompareFileDiff(ctx, from, to, file, options)
		})
		var diffState *editor.DiffState
		if err == nil && (diff.Patch != "" || diff.OldText != "" || diff.NewText != "") {
			layout := editor.DiffUnified
			if split {
				layout = editor.DiffSplit
			}
			diffState, err = buildDiffState(layout, wrap, repository.File{Path: file.Path}, diff, used)
			if diffState != nil {
				diffState.Connectors = connectors
				applyCompareMovedNotes(diffState, moved)
			}
		}
		h.post(func() {
			if h.closed || token != h.state.token || seq != h.state.diffSeq || h.state.diffKey != key {
				return
			}
			h.state.diffLoading = false
			if err != nil {
				h.state.diffError = safeError(err)
				h.publishDiff()
				return
			}
			if tooLarge {
				h.state.wholeDiff = false
				h.state.diffNotice = h.text("Too large to show whole") + ": " +
					h.text("The usual lines around each change are shown instead.")
			}
			if used.ContextLines == wholeFileContextLines && diffState != nil && len(diffState.Hunks()) > 0 {
				diffState.GoToHunk(0)
			}
			h.state.diffPatch = diff.Patch
			h.state.diffState = diffState
			h.publishDiff()
		})
	}()
}

func applyCompareMovedNotes(state *editor.DiffState, moved bool) bool {
	if state == nil {
		return false
	}
	if moved && len(state.Annotations) > 0 {
		if state.RenderAnnotation == nil {
			state.RenderAnnotation = renderMovedLine
			return true
		}
		return false
	}
	if state.RenderAnnotation != nil && !moved {
		state.RenderAnnotation = nil
		return true
	}
	return false
}

func (h *compareWindowHost) toggleWhitespace() {
	h.state.options.IgnoreWhitespace = !h.state.options.IgnoreWhitespace
	h.handoffArmed = false
	if h.effectiveTab() != compareTabFiles && h.commitsAvailable() {
		h.resetCommitDiff()
		h.publishDiff()
		if commit, ok := h.selectedCommit(); ok {
			if state := &h.state.commits; state.selectedFile >= 0 && state.selectedFile < len(state.files) {
				h.requestCommitFileDiff(commit, state.files[state.selectedFile])
			}
		}
		return
	}
	if h.state.appliedFrom != "" || h.state.filesLoading {
		if h.state.filesLoading {
			h.state.filesLoading = false
		}
		h.begin()
		return
	}
	h.publishHeader()
}

func (h *compareWindowHost) toggleWholeFile() {
	if h.closed {
		return
	}
	h.state.wholeDiff = !h.state.wholeDiff
	h.handoffArmed = false
	if h.effectiveTab() != compareTabFiles && h.commitsAvailable() {
		h.resetCommitDiff()
		h.publishDiff()
		if commit, ok := h.selectedCommit(); ok {
			if state := &h.state.commits; state.selectedFile >= 0 && state.selectedFile < len(state.files) {
				h.requestCommitFileDiff(commit, state.files[state.selectedFile])
			}
		}
		return
	}
	h.clearFileDiff()
	h.publishDiff()
	h.requestFileDiff()
}

func (h *compareWindowHost) toggleDiffLayout() {
	h.state.diffSplit = !h.state.diffSplit
	h.applyPresentationChange()
}

func (h *compareWindowHost) toggleDiffWrap() {
	h.state.diffWrap = !h.state.diffWrap
	h.applyPresentationChange()
}

func (h *compareWindowHost) toggleDiffConnectors() {
	h.state.diffConnectors = !h.state.diffConnectors
	h.applyPresentationChange()
}

func (h *compareWindowHost) toggleDiffMovedLines() {
	h.state.diffMoved = !h.state.diffMoved
	h.applyPresentationChange()
}

func (h *compareWindowHost) applyPresentationChange() {
	layout := editor.DiffUnified
	if h.state.diffSplit {
		layout = editor.DiffSplit
	}
	update := func(state *editor.DiffState) {
		if state == nil {
			return
		}
		state.Layout = layout
		state.Wrap = h.state.diffWrap
		state.Connectors = h.state.diffConnectors
		applyCompareMovedNotes(state, h.state.diffMoved)
		state.Refresh()
	}
	update(h.state.diffState)
	update(h.state.commits.diffState)
	h.publishDiff()
}

func (h *compareWindowHost) toggleListCollapsed() {
	h.state.listCollapsed = !h.state.listCollapsed
	h.publishResults()
}

func (h *compareWindowHost) toggleMaximizeDiff() {
	h.state.maxDiff = !h.state.maxDiff
	if h.state.maxDiff {
		h.state.listCollapsed = false
	}
	h.publishResults()
}

func (h *compareWindowHost) commitsAvailable() bool {
	state := &h.state.commits
	return state.loaded && len(state.comparison.Ahead)+len(state.comparison.Behind) > 0
}

func (h *compareWindowHost) shownCommits() []repository.Commit {
	if h.state.tab == compareTabBehind {
		return h.state.commits.comparison.Behind
	}
	return h.state.commits.comparison.Ahead
}

func (h *compareWindowHost) effectiveTab() compareTab {
	if h.state.tab != compareTabFiles && !h.commitsAvailable() {
		return compareTabFiles
	}
	return h.state.tab
}

func (h *compareWindowHost) selectedCommit() (repository.Commit, bool) {
	shown := h.shownCommits()
	index := h.state.commits.selected
	if h.effectiveTab() == compareTabFiles || index < 0 || index >= len(shown) {
		return repository.Commit{}, false
	}
	return shown[index], true
}

func (h *compareWindowHost) setCompareCommits(comparison repository.CommitComparison) {
	h.resetCommitState()
	state := &h.state.commits
	state.loaded = true
	state.comparison = comparison
	switch {
	case len(comparison.Ahead) > 0:
		h.state.tab = compareTabAhead
	case len(comparison.Behind) > 0:
		h.state.tab = compareTabBehind
	default:
		h.state.tab = compareTabFiles
	}
	if h.state.tab != compareTabFiles {
		state.selected = 0
	}
}

func (h *compareWindowHost) selectTab(tab compareTab) {
	if tab < compareTabAhead || tab > compareTabFiles || h.state.tab == tab {
		return
	}
	h.state.tab = tab
	h.state.commits.selected = 0
	h.clearFileDiff()
	h.resetCommitDiff()
	h.syncDraftSignals()
	h.publishResults()
	if h.effectiveTab() == compareTabFiles {
		h.requestFileDiff()
		return
	}
	h.ensureCommitReads()
	state := &h.state.commits
	if commit, ok := h.selectedCommit(); ok && !state.diffLoading &&
		state.selectedFile >= 0 && state.selectedFile < len(state.files) {
		h.requestCommitFileDiff(commit, state.files[state.selectedFile])
	}
}

func (h *compareWindowHost) ensureCommitReads() {
	if !h.commitsAvailable() || h.effectiveTab() == compareTabFiles {
		return
	}
	shown := h.shownCommits()
	if len(shown) == 0 {
		return
	}
	index := h.state.commits.selected
	if index < 0 || index >= len(shown) {
		index = 0
		h.state.commits.selected = 0
	}
	commit := shown[index]
	h.requestCommitMessage(commit)
	h.requestCommitFiles(commit)
}

func (h *compareWindowHost) selectCommit(index int) {
	shown := h.shownCommits()
	if index < 0 || index >= len(shown) {
		return
	}
	if h.state.commits.selected == index && h.state.commits.filesHash == shown[index].Hash {
		return
	}
	h.state.commits.selected = index
	h.clearCommitDetail()
	h.publishList()
	h.publishDiff()
	h.ensureCommitReads()
}

func (h *compareWindowHost) requestCommitMessage(commit repository.Commit) {
	state := &h.state.commits
	message := &state.message
	if message.hash == commit.Hash || h.reader.commitMessage == nil {
		return
	}
	if message.cancel != nil {
		message.cancel()
		message.cancel = nil
	}
	message.generation++
	generation := message.generation
	message.hash = commit.Hash
	message.message = repository.CommitMessage{}
	message.loading = true
	message.error = ""
	ctx, cancel := context.WithCancel(h.ctx)
	message.cancel = cancel
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		result, err := read.CommitMessage(ctx, commit)
		h.post(func() {
			current := &h.state.commits.message
			if h.closed || generation != current.generation || current.hash != commit.Hash {
				return
			}
			current.loading = false
			if err != nil {
				if ctx.Err() == nil {
					current.error = safeError(err)
				}
			} else {
				current.message = result
			}
			h.publishDiff()
		})
	}()
}

func (h *compareWindowHost) requestCommitFiles(commit repository.Commit) {
	state := &h.state.commits
	if h.reader.commitFiles == nil {
		return
	}
	if state.filesHash == commit.Hash && (state.filesLoading || state.filesError != "" || state.files != nil) {
		return
	}
	if h.commitFilesCancel != nil {
		h.commitFilesCancel()
		h.commitFilesCancel = nil
	}
	state.token++
	token := state.token
	state.filesHash = commit.Hash
	state.filesLoading = true
	state.filesError = ""
	state.files = nil
	state.fileRows = nil
	state.selectedFileRow, state.selectedFile = -1, -1
	h.resetCommitDiff()
	h.publishDiff()
	ctx, cancel := context.WithCancel(h.ctx)
	h.commitFilesCancel = cancel
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		files, err := read.CommitFiles(ctx, commit)
		h.post(func() {
			current := &h.state.commits
			if h.closed || token != current.token || current.filesHash != commit.Hash {
				return
			}
			current.filesLoading = false
			if err != nil {
				current.filesError = safeError(err)
				h.publishDiff()
				return
			}
			if files == nil {
				files = []repository.CommitFile{}
			}
			current.files = files
			if len(files) > 0 {
				current.selectedFile = 0
			}
			h.rebuildCommitFileRows()
			h.publishDiff()
			if current.selectedFile >= 0 && current.selectedFile < len(files) {
				h.requestCommitFileDiff(commit, files[current.selectedFile])
			}
		})
	}()
}

func (h *compareWindowHost) rebuildCommitFileRows() {
	state := &h.state.commits
	paths := make([]string, len(state.files))
	for index, file := range state.files {
		paths[index] = file.Path
	}
	if h.state.collapsedDirs == nil {
		h.state.collapsedDirs = map[string]bool{}
	}
	rows := buildFileTreeRows(paths, h.state.fileTree, h.state.collapsedDirs, compareWindowCommitTreeScope)
	state.fileRows = rows
	if state.selectedFile < 0 && len(state.files) > 0 {
		state.selectedFile = 0
	}
	state.selectedFileRow = -1
	for row, item := range rows {
		if !item.isDirectory() && item.source == state.selectedFile {
			state.selectedFileRow = row
			break
		}
	}
	if state.selectedFileRow < 0 {
		for row, item := range rows {
			if !item.isDirectory() {
				state.selectedFileRow, state.selectedFile = row, item.source
				break
			}
		}
	}
}

func (h *compareWindowHost) selectCommitFileRow(row int) {
	state := &h.state.commits
	if row < 0 || row >= len(state.fileRows) {
		return
	}
	item := state.fileRows[row]
	if item.isDirectory() {
		if h.state.collapsedDirs == nil {
			h.state.collapsedDirs = map[string]bool{}
		}
		key := fileTreeCollapseKey(compareWindowCommitTreeScope, item.path)
		h.state.collapsedDirs[key] = !h.state.collapsedDirs[key]
		h.rebuildCommitFileRows()
		h.publishDiff()
		return
	}
	previous := state.selectedFile
	chooseFileTreeRow(state.fileRows, row, &state.selectedFileRow, &state.selectedFile)
	if state.selectedFile != previous || state.selectedFile < 0 {
		h.resetCommitDiff()
		h.publishDiff()
		if commit, ok := h.selectedCommit(); ok && state.selectedFile >= 0 && state.selectedFile < len(state.files) {
			h.requestCommitFileDiff(commit, state.files[state.selectedFile])
		}
		return
	}
	h.publishDiff()
}

func (h *compareWindowHost) requestCommitFileDiff(commit repository.Commit, file repository.CommitFile) {
	state := &h.state.commits
	if h.reader.commitFileDiff == nil {
		return
	}
	if state.diffHash == commit.Hash && state.diffPath == file.Path &&
		(state.diffLoading || state.diffState != nil || state.diffMedia != nil || state.diffError != "" || state.diffPatch != "") {
		return
	}
	if h.commitDiffCancel != nil {
		h.commitDiffCancel()
		h.commitDiffCancel = nil
	}
	h.commitDiffSeq++
	seq := h.commitDiffSeq
	state.diffHash, state.diffPath = commit.Hash, file.Path
	state.diffLoading = true
	state.diffError = ""
	state.diffState = nil
	state.diffMedia = nil
	state.diffPatch = ""
	h.publishDiff()
	split := h.state.diffSplit
	wrap := h.state.diffWrap
	connectors := h.state.diffConnectors
	moved := h.state.diffMoved
	whole := h.state.wholeDiff
	options := repository.DiffOptions{ContextLines: 3, IgnoreWhitespace: h.state.options.IgnoreWhitespace}
	if h.state.appliedOptions.ContextLines > 0 {
		options.ContextLines = h.state.appliedOptions.ContextLines
	}
	ctx, cancel := context.WithCancel(h.ctx)
	h.commitDiffCancel = cancel
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		diff, used, tooLarge, err := readWholeDiff(options, whole, func(options repository.DiffOptions) (repository.Diff, error) {
			return read.CommitFileDiff(ctx, commit, file, options)
		})
		var diffState *editor.DiffState
		var media *mediaReview
		if err == nil {
			layout := editor.DiffUnified
			if split {
				layout = editor.DiffSplit
			}
			diffState, err = buildDiffState(layout, wrap, repository.File{Path: file.Path}, diff, used)
			if diffState != nil {
				diffState.Connectors = connectors
				applyCompareMovedNotes(diffState, moved)
			}
			if err == nil && diffState == nil && isMediaPath(file.Path) && read.media != nil {
				pair, mediaErr := read.Media(ctx, repository.MediaRequest{
					Source: repository.MediaCommit, Commit: commit, CommitFile: file,
				})
				if mediaErr != nil {
					err = mediaErr
				} else {
					media = &mediaReview{old: decodeMediaPreview(pair.Old), new: decodeMediaPreview(pair.New)}
				}
			}
		}
		h.post(func() {
			current := &h.state.commits
			if h.closed || seq != h.commitDiffSeq || current.diffHash != commit.Hash || current.diffPath != file.Path {
				return
			}
			current.diffLoading = false
			if err != nil {
				current.diffError = safeError(err)
				h.publishDiff()
				return
			}
			if tooLarge {
				h.state.wholeDiff = false
				h.state.diffNotice = h.text("Too large to show whole") + ": " +
					h.text("The usual lines around each change are shown instead.")
			}
			if used.ContextLines == wholeFileContextLines && diffState != nil && len(diffState.Hunks()) > 0 {
				diffState.GoToHunk(0)
			}
			current.diffPatch = diff.Patch
			current.diffState = diffState
			current.diffMedia = media
			h.publishDiff()
		})
	}()
}

func (h *compareWindowHost) retryCommitFiles() {
	state := &h.state.commits
	state.filesHash = ""
	state.filesError = ""
	if commit, ok := h.selectedCommit(); ok {
		h.requestCommitFiles(commit)
	}
}

func (h *compareWindowHost) retryCommitFileDiff() {
	state := &h.state.commits
	state.diffHash, state.diffPath = "", ""
	if commit, ok := h.selectedCommit(); ok && state.selectedFile >= 0 && state.selectedFile < len(state.files) {
		h.requestCommitFileDiff(commit, state.files[state.selectedFile])
	}
}

func (h *compareWindowHost) setConflictView(view conflictView) {
	if view < conflictViewSides || view > conflictViewBaseTheirs || h.state.conflicts.view == view {
		return
	}
	h.state.conflicts.view = view
	h.syncDraftSignals()
	if h.state.mode == compareModeConflicts {
		h.clearFileDiff()
		h.publishDiff()
		h.requestFileDiff()
		return
	}
	h.publishHeader()
}

func (h *compareWindowHost) currentPatch() (path, patch string) {
	if h.effectiveTab() != compareTabFiles {
		state := &h.state.commits
		if state.selectedFile >= 0 && state.selectedFile < len(state.files) {
			return state.files[state.selectedFile].Path, state.diffPatch
		}
		return "", ""
	}
	if h.state.selected < 0 || h.state.selected >= len(h.state.files) {
		return "", ""
	}
	return h.state.files[h.state.selected].Path, h.state.diffPatch
}

func (h *compareWindowHost) patchDefaultPath(name string) string {
	if h.isRemote || h.repoRoot == "" {
		return name
	}
	return filepath.Join(h.repoRoot, name)
}

func (h *compareWindowHost) saveSelectedDiff() {
	if h.closed {
		return
	}
	path, patch := h.currentPatch()
	if path == "" || patch == "" {
		return
	}
	var parent *mygo.Window
	if h.backend != nil {
		parent = h.backend.NativeWindow()
	}
	opts := mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       h.text("Save diff"),
		DefaultPath: h.patchDefaultPath(diffFileName(shownDiff{path: path})),
		ButtonLabel: h.text("Save"),
		Filters: []mygo.FileFilter{
			{Name: h.text("Patch files"), Extensions: []string{"patch", "diff"}},
		},
	}
	ctx := h.ctx
	go func() {
		defer recoverBackgroundLog()
		target, err := chooseSavePath(opts)
		if err == nil && target != "" && ctx.Err() == nil {
			err = os.WriteFile(target, []byte(patch), 0o644)
		}
		h.post(func() {
			if h.closed {
				return
			}
			switch {
			case err != nil:
				h.state.notice = h.text("Could not save the diff") + ": " + safeError(err)
			case target != "":
				h.state.notice = h.text("Saved the diff") + ": " + target
			}
			h.publishHeader()
			h.publishDiff()
		})
	}()
}

func (h *compareWindowHost) saveWholeComparisonDiff() {
	state := &h.state
	if h.closed || state.appliedFrom == "" || len(state.files) == 0 ||
		state.filesLoading || state.wholeDiffLoading || state.mode == compareModeConflicts {
		return
	}
	state.wholeDiffLoading = true
	h.publishHeader()
	from := state.appliedFrom
	if state.appliedBase != "" {
		from = state.appliedBase
	}
	to := state.appliedTo
	options := state.appliedOptions
	token := state.token
	var parent *mygo.Window
	if h.backend != nil {
		parent = h.backend.NativeWindow()
	}
	opts := mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       h.text("Save comparison diff"),
		DefaultPath: h.patchDefaultPath("comparison.patch"),
		ButtonLabel: h.text("Save"),
		Filters: []mygo.FileFilter{
			{Name: h.text("Patch files"), Extensions: []string{"patch", "diff"}},
		},
	}
	ctx := h.ctx
	read := h.reader
	go func() {
		defer recoverBackgroundLog()
		var err error
		var target string
		target, err = chooseSavePath(opts)
		if err == nil && target != "" && ctx.Err() == nil {
			if read.writeComparePatch != nil {
				err = writeFileWhole(target, func(out io.Writer) error {
					return read.WriteComparePatch(ctx, from, to, out)
				})
			} else if read.compareDiff != nil {
				var diff repository.Diff
				diff, err = read.CompareDiff(ctx, from, to, options)
				if err == nil {
					err = os.WriteFile(target, []byte(diff.Patch), 0o644)
				}
			} else {
				err = errCompareReadUnavailable
			}
		}
		h.post(func() {
			if h.closed {
				return
			}
			if token == h.state.token {
				h.state.wholeDiffLoading = false
			}
			switch {
			case err != nil:
				h.state.notice = h.text("Could not save the diff") + ": " + safeError(err)
			case target != "":
				h.state.notice = h.text("Saved the diff") + ": " + target
			}
			h.publishHeader()
			h.publishResults()
		})
	}()
}

func (h *compareWindowHost) chooseAmbiguous(commit repository.Commit) {
	failure := h.state.ambiguous
	if failure == nil {
		return
	}
	if strings.TrimSpace(h.state.from) == failure.Expression {
		h.state.from = commit.Hash
	}
	if strings.TrimSpace(h.state.to) == failure.Expression {
		h.state.to = commit.Hash
	}
	h.syncDraftSignals()
	h.begin()
}

func (h *compareWindowHost) refChoicesFor(typed string, filtering bool) []string {
	return filterCompareRefChoices(h.refChoices, typed, filtering)
}

func (h *compareWindowHost) directionText() string {
	from, to := strings.TrimSpace(h.state.from), strings.TrimSpace(h.state.to)
	if from == "" || to == "" {
		return ""
	}
	from, to = shortCompareRevision(from), shortCompareRevision(to)
	if h.state.mode == compareModeConflicts {
		return ""
	}
	if h.state.mode == compareModeBranch {
		return h.textf("Shows what merging %[1]s into %[2]s would bring in.", to, from)
	}
	return h.textf("Shows every difference from %[1]s to %[2]s, including changes made on either side.", from, to)
}

func (h *compareWindowHost) refCaptions() (from, to string) {
	if h.state.mode == compareModeBranch || h.state.mode == compareModeConflicts {
		return "Base (merge target)", "Compare (changes to merge)"
	}
	return "From ref", "To ref"
}
