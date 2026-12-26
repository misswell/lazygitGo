package app

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalWorkspaceTreeWidth      float32 = 200
	professionalWorkspacePathBarHeight  float32 = 30
	professionalWorkspaceTableHeader    float32 = 30
	professionalWorkspaceListRowHeight  float32 = 30
	professionalWorkspaceTreeRowHeight  float32 = 26
	professionalWorkspaceDirLimit               = 10000
	professionalWorkspaceTreeRowLimit           = 10000
	professionalWorkspaceGridCardWidth  float32 = 100
	professionalWorkspaceGridCardHeight float32 = 88
	professionalWorkspaceGridRowHeight          = professionalWorkspaceGridCardHeight + 12
	professionalWorkspaceGridGap        float32 = 10
	professionalWorkspaceTreeIndentStep float32 = 14
)

type professionalWorkspaceSort int

const (
	professionalWorkspaceSortName professionalWorkspaceSort = iota
	professionalWorkspaceSortSize
	professionalWorkspaceSortStatus
)

type professionalWorkspaceViewMode int

const (
	professionalWorkspaceListView professionalWorkspaceViewMode = iota
	professionalWorkspaceGridView
)

type professionalWorkspaceStatus int

const (
	professionalWorkspaceStatusNone professionalWorkspaceStatus = iota
	professionalWorkspaceStatusModified
	professionalWorkspaceStatusAdded
	professionalWorkspaceStatusUntracked
	professionalWorkspaceStatusDeleted
	professionalWorkspaceStatusConflict
)

func (status professionalWorkspaceStatus) label() string {
	switch status {
	case professionalWorkspaceStatusModified:
		return "Modified"
	case professionalWorkspaceStatusAdded:
		return "Added"
	case professionalWorkspaceStatusUntracked:
		return "Untracked"
	case professionalWorkspaceStatusDeleted:
		return "Deleted"
	case professionalWorkspaceStatusConflict:
		return "Conflict"
	}
	return ""
}

type professionalWorkspaceEntry struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	ModTime time.Time
	Status  professionalWorkspaceStatus
	// Lock is left empty when the repository does not expose lock ownership.
	Lock string
}

type professionalWorkspaceTreeRow struct {
	Entry    professionalWorkspaceEntry
	Depth    int
	Expanded bool
	Loading  bool
	Root     bool
}

type professionalWorkspaceTreeState struct {
	expanded map[string]bool
	children map[string][]professionalWorkspaceEntry
	loading  map[string]bool
	errors   map[string]string
	tokens   map[string]uint64
	rows     []professionalWorkspaceTreeRow
	list     listState
	selected int
}

type professionalWorkspaceState struct {
	active      bool
	pending     bool
	initialized bool
	root        string
	generation  uint64
	session     repository.Session

	path      string
	pathInput string
	entries   []professionalWorkspaceEntry
	ordered   []professionalWorkspaceEntry
	loading   bool
	loaded    bool
	err       string
	truncated bool
	token     uint64

	sort           professionalWorkspaceSort
	descending     bool
	viewMode       professionalWorkspaceViewMode
	selected       int
	gridRow        int
	gridColumns    int
	focusSelection bool
	list           listState
	orderDirty     bool

	statusSnapshot uint64
	statusCount    int
	statusFiles    map[string]repository.File
	statusDirs     map[string]professionalWorkspaceStatus

	treeOpen           bool
	treeDefaultApplied bool
	treeWidth          float32 // measured width used by the History split
	treePreferredWidth float32 // user's drag, independent of temporary constraints
	tree               professionalWorkspaceTreeState
	treeRevision       int
}

type professionalWorkspaceDirResult struct {
	Entries   []professionalWorkspaceEntry
	Truncated bool
}

type professionalWorkspaceDirReader func(context.Context, remoteWorkspaceClient, string, string, int) (professionalWorkspaceDirResult, error)

// professionalWorkspaceReadDir is replaceable in tests so a stale result can
// be held while the repository, session or current directory changes.
var professionalWorkspaceReadDir professionalWorkspaceDirReader = readProfessionalWorkspaceDir

func (s *professionalWorkspaceState) resetForRepository(root string, generation uint64, session repository.Session) {
	pending := s.pending
	*s = professionalWorkspaceState{
		pending:        false,
		initialized:    true,
		root:           root,
		generation:     generation,
		session:        session,
		sort:           professionalWorkspaceSortName,
		viewMode:       professionalWorkspaceGridView,
		selected:       -1,
		gridRow:        -1,
		orderDirty:     true,
		statusSnapshot: ^uint64(0),
		active:         pending,
	}
	s.list.Selected = &s.selected
	s.list.KeepPlace = true
	s.tree.list.Selected = &s.tree.selected
	s.tree.list.KeepPlace = true
	s.tree.expanded = map[string]bool{"": true}
	s.tree.children = map[string][]professionalWorkspaceEntry{}
	s.tree.loading = map[string]bool{}
	s.tree.errors = map[string]string{}
	s.tree.tokens = map[string]uint64{}
}

func sameProfessionalWorkspaceSession(left, right repository.Session) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	lv, rv := reflect.ValueOf(left), reflect.ValueOf(right)
	if lv.Type() != rv.Type() {
		return false
	}
	if lv.Kind() == reflect.Pointer {
		return lv.Pointer() == rv.Pointer()
	}
	// A session may be a value carrying slices or maps. DeepEqual avoids the
	// panic that comparing such a dynamic interface value directly would cause.
	return reflect.DeepEqual(left, right)
}

func (a *app) syncProfessionalWorkspaceIdentity() bool {
	s := &a.professionalWorkspace
	if s.initialized && s.root == a.snapshot.Root && s.generation == a.generation {
		if s.session == nil || a.session == nil {
			if s.session == nil && a.session == nil {
				return false
			}
		} else {
			lv, rv := reflect.ValueOf(s.session), reflect.ValueOf(a.session)
			if lv.Type() == rv.Type() {
				if lv.Kind() != reflect.Pointer || lv.Pointer() == rv.Pointer() {
					return false
				}
			}
		}
	}
	s.resetForRepository(a.snapshot.Root, a.generation, a.session)
	return true
}

// professionalWorkspaceShown reports whether the workspace section should
// render the directory browser rather than the retained code editor.
func (a *app) professionalWorkspaceShown() bool {
	if !a.professionalShellActive() {
		return false
	}
	a.syncProfessionalWorkspaceIdentity()
	return a.professionalWorkspace.active
}

// prepareProfessionalWorkspaceStart records the default Workspace landing
// while repositoryStartSection still has the opening choice, resumed session
// and pending file reads in view. The repository identity sync consumes the
// one-shot pending start on the page's first render; later moves to the editor
// therefore stay on the editor.
func (a *app) prepareProfessionalWorkspaceStart() {
	if a == nil || a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.initialized && s.root == a.snapshot.Root && s.generation == a.generation {
		return
	}
	if a.professionalWorkspaceStartupAllowsBrowser() {
		s.pending = true
	}
}

// openParityWorkspace enters the workspace file browser. Plain folders and jj
// workspaces keep the established editor behavior.
func (a *app) openParityWorkspace() {
	if a.state == stateLoading && a.openingPreview != nil {
		if a.professionalWorkspaceStartupAllowsBrowser() {
			a.professionalWorkspace.pending = true
			a.openNavSection(sectionCode)
		}
		return
	}
	if a.state != stateReady || a.snapshot.Root == "" || a.editorOnlyWorkspace() || a.jjMode() ||
		!a.sectionVisible(sectionCode) {
		a.professionalWorkspace.active = false
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	s.active = true
	a.setWorkspaceTab(sectionCode)
	if s.treeOpen {
		a.ensureProfessionalWorkspaceTreeDir("")
		a.expandProfessionalWorkspaceTreePath(s.path)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	if !s.loaded && !s.loading {
		a.requestProfessionalWorkspaceDir(s.path, false)
	}
	redraw()
}

// The measured compact workspace opens with its tree. Other entry pages and
// wider or very narrow windows keep their content space until the user asks.
func (a *app) applyProfessionalWorkspaceTreeDefault() {
	s := &a.professionalWorkspace
	if s.treeDefaultApplied {
		return
	}
	s.treeDefaultApplied = true
	width := ui.Untrack(ui.Current().Size().Get).Width
	s.treeOpen = width >= professionalHeaderTinyMaxWidth && width < professionalHeaderWideMinWidth
	if s.treeOpen {
		a.professional.auxPanel = professionalAuxNone
	}
}

// professionalWorkspaceStartupAllowsBrowser keeps explicit start-page,
// open-file and restored-editor launches on the editor.
func (a *app) professionalWorkspaceStartupAllowsBrowser() bool {
	if a.editorOnlyWorkspace() || a.jjMode() {
		return false
	}
	if a.startFileOnce != "" || a.filesToOpenOnReady != nil || a.startSectionOnce != 0 {
		return false
	}
	if a.settings.StartSection != "" || a.settings.OpenRepositoriesOnOverview && a.sectionVisible(sectionOverview) {
		return false
	}
	if a.resume.active || a.code.active != "" || len(a.code.allTabs()) > 0 {
		return false
	}
	if preview := a.openingPreview; preview != nil && (preview.plain || preview.choice != 0 || preview.restore != "") {
		return false
	}
	return true
}

// toggleParityDirectory opens or closes the directory-tree drawer.
func (a *app) toggleParityDirectory() {
	if a.state != stateReady || a.snapshot.Root == "" || a.editorOnlyWorkspace() || a.jjMode() ||
		!a.sectionVisible(sectionCode) {
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	s.treeDefaultApplied = true
	s.treeOpen = !s.treeOpen
	if s.treeOpen {
		a.professional.auxPanel = professionalAuxNone
		if s.tree.expanded == nil {
			s.tree.expanded = map[string]bool{}
		}
		s.tree.expanded[""] = true
		if s.tree.errors != nil {
			delete(s.tree.errors, "")
		}
		a.ensureProfessionalWorkspaceTreeDir("")
		a.expandProfessionalWorkspaceTreePath(s.path)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	redraw()
}

func (a *app) requestProfessionalWorkspaceDir(relative string, keepSelection bool) {
	a.requestProfessionalWorkspaceDirSelected(relative, keepSelection, "")
}

func (a *app) requestProfessionalWorkspaceDirSelected(relative string, keepSelection bool, requestedPath string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	if relative != "" && !validCodeManagedPath(relative) {
		a.notify("error", tr("Invalid folder path"), tr("Enter a folder inside this repository."))
		return
	}
	s := &a.professionalWorkspace
	if a.syncProfessionalWorkspaceIdentity() {
		relative = s.path
	}
	selectedPath := requestedPath
	s.focusSelection = requestedPath != ""
	if keepSelection && s.selected >= 0 && s.selected < len(s.ordered) {
		selectedPath = s.ordered[s.selected].Path
	}
	s.path = relative
	s.pathInput = relative
	s.token++
	token := s.token
	s.loading = true
	s.loaded = false
	s.err = ""
	s.truncated = false
	s.entries = nil
	s.ordered = nil
	s.selected = -1
	s.gridRow = -1
	s.orderDirty = false
	s.list.Choose(-1)

	root, generation, session := a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	remote := a.location.IsRemote()
	var client remoteWorkspaceClient
	var clientErr error
	if remote {
		client, clientErr = a.remoteWorkspaceClient()
	}
	reader := professionalWorkspaceReadDir
	go func() {
		defer a.recoverBackground()
		var result professionalWorkspaceDirResult
		var err error
		if clientErr != nil {
			err = clientErr
		} else {
			result, err = reader(ctx, client, root, relative, professionalWorkspaceDirLimit)
		}
		a.updateChanged(func() bool {
			if token != s.token || generation != a.generation || root != a.snapshot.Root ||
				relative != s.path || !sameProfessionalWorkspaceSession(a.session, session) || ctx.Err() != nil {
				return false
			}
			s.loading = false
			s.loaded = true
			if err != nil {
				s.err = safeError(err)
				s.entries, s.ordered = nil, nil
				s.selected, s.gridRow = -1, -1
				s.list.Choose(-1)
				return a.workspaceTab == sectionCode && s.active
			}
			s.entries = result.Entries
			s.truncated = result.Truncated
			a.sortProfessionalWorkspaceEntries()
			if selectedPath != "" {
				for i, entry := range s.ordered {
					if entry.Path == selectedPath {
						s.selected = i
						break
					}
				}
			}
			if s.viewMode == professionalWorkspaceListView && s.selected < 0 && len(s.ordered) > 0 {
				s.selected = 0
			}
			if s.viewMode == professionalWorkspaceGridView {
				s.gridRow = -1
				if s.selected >= 0 {
					s.gridRow = s.selected / max(s.gridColumns, 1)
				}
				s.list.Selected = &s.gridRow
				s.list.Choose(s.gridRow)
			} else {
				s.list.Selected = &s.selected
				s.list.Choose(s.selected)
			}
			if requestedPath != "" {
				s.list.ScrollIntoView(*s.list.Selected)
			}
			return a.workspaceTab == sectionCode && s.active
		})
	}()
}

func (a *app) ensureProfessionalWorkspaceTreeDir(relative string) {
	if relative != "" && !validCodeManagedPath(relative) {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.children == nil {
		s.tree.children = map[string][]professionalWorkspaceEntry{}
	}
	if _, ok := s.tree.children[relative]; ok {
		return
	}
	if s.tree.loading[relative] || s.tree.errors[relative] != "" {
		return
	}
	a.requestProfessionalWorkspaceTreeDir(relative)
}

func (a *app) requestProfessionalWorkspaceTreeDir(relative string) {
	a.requestProfessionalWorkspaceTreeDirs([]string{relative})
}

// Refresh only the expanded levels, in one worker. Keep a token per
// directory so a later navigation can supersede part of a refresh.
func (a *app) requestProfessionalWorkspaceTreeDirs(paths []string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.loading == nil {
		s.tree.loading = map[string]bool{}
	}
	if s.tree.tokens == nil {
		s.tree.tokens = map[string]uint64{}
	}
	if s.tree.errors == nil {
		s.tree.errors = map[string]string{}
	}
	type read struct {
		path   string
		token  uint64
		result professionalWorkspaceDirResult
		err    error
	}
	reads := make([]read, 0, len(paths))
	for _, relative := range paths {
		if relative != "" && !validCodeManagedPath(relative) {
			continue
		}
		s.tree.tokens[relative]++
		reads = append(reads, read{path: relative, token: s.tree.tokens[relative]})
		s.tree.loading[relative] = true
		delete(s.tree.errors, relative)
	}
	if len(reads) == 0 {
		return
	}

	root, generation, session := a.snapshot.Root, a.generation, a.session
	ctx := a.repositoryWork.Context()
	remote := a.location.IsRemote()
	var client remoteWorkspaceClient
	var clientErr error
	if remote {
		client, clientErr = a.remoteWorkspaceClient()
	}
	reader := professionalWorkspaceReadDir
	go func() {
		defer a.recoverBackground()
		for i := range reads {
			if ctx.Err() != nil {
				return
			}
			r := &reads[i]
			r.err = clientErr
			if clientErr == nil {
				r.result, r.err = reader(ctx, client, root, r.path, professionalWorkspaceDirLimit)
			}
		}
		a.updateChanged(func() bool {
			if generation != a.generation || root != a.snapshot.Root ||
				!sameProfessionalWorkspaceSession(a.session, session) || ctx.Err() != nil {
				return false
			}
			if s.tree.children == nil {
				s.tree.children = map[string][]professionalWorkspaceEntry{}
			}
			changed := false
			for _, r := range reads {
				if s.tree.tokens[r.path] != r.token {
					continue
				}
				changed = true
				s.tree.loading[r.path] = false
				if r.err != nil {
					s.tree.errors[r.path] = safeError(r.err)
					continue
				}
				s.tree.children[r.path] = r.result.Entries
				delete(s.tree.errors, r.path)
			}
			if !changed {
				return false
			}
			a.rebuildProfessionalWorkspaceTreeRows()
			return s.treeOpen
		})
	}()
}

func (a *app) expandProfessionalWorkspaceTreePath(relative string) {
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	s.tree.expanded[""] = true
	a.ensureProfessionalWorkspaceTreeDir("")
	if relative == "" {
		return
	}
	prefix := ""
	for _, part := range strings.Split(relative, "/") {
		if part == "" {
			continue
		}
		prefix = joinCodePath(prefix, part)
		s.tree.expanded[prefix] = true
		a.ensureProfessionalWorkspaceTreeDir(prefix)
	}
}

func (a *app) rebuildProfessionalWorkspaceTreeRows() {
	s := &a.professionalWorkspace
	rows := make([]professionalWorkspaceTreeRow, 0, 64)
	rows = append(rows, professionalWorkspaceTreeRow{
		Entry: professionalWorkspaceEntry{IsDir: true},
		Root:  true, Expanded: true,
	})
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		if depth > 64 || len(rows) >= professionalWorkspaceTreeRowLimit {
			return
		}
		children := append([]professionalWorkspaceEntry(nil), s.tree.children[parent]...)
		sort.SliceStable(children, func(i, j int) bool {
			if children[i].IsDir != children[j].IsDir {
				return children[i].IsDir
			}
			return strings.ToLower(children[i].Name) < strings.ToLower(children[j].Name)
		})
		for _, entry := range children {
			if len(rows) >= professionalWorkspaceTreeRowLimit {
				continue
			}
			expanded := s.tree.expanded[entry.Path]
			rows = append(rows, professionalWorkspaceTreeRow{
				Entry: entry, Depth: depth, Expanded: expanded, Loading: s.tree.loading[entry.Path],
			})
			if entry.IsDir && expanded {
				walk(entry.Path, depth+1)
			}
		}
	}
	walk("", 1)
	if s.tree.selected >= len(s.tree.rows) {
		s.tree.selected = 0
	} else if s.tree.selected > 0 {
		selected := s.tree.rows[s.tree.selected].Entry.Path
		s.tree.selected = 0
		for i, row := range rows {
			if row.Entry.Path == selected {
				s.tree.selected = i
				break
			}
		}
	}
	s.tree.rows = rows
	s.treeRevision++
}

func (a *app) toggleProfessionalWorkspaceTreeDir(relative string) {
	if relative == "" {
		return
	}
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	if s.tree.expanded[relative] {
		s.tree.expanded[relative] = false
	} else {
		s.tree.expanded[relative] = true
		a.ensureProfessionalWorkspaceTreeDir(relative)
	}
	a.rebuildProfessionalWorkspaceTreeRows()
	redraw()
}

func (a *app) openProfessionalWorkspaceTreeEntry(row professionalWorkspaceTreeRow) {
	a.openParityWorkspace()
	if row.Root {
		a.navigateProfessionalWorkspace("")
		return
	}
	if !row.Entry.IsDir {
		parent := path.Dir(row.Entry.Path)
		if parent == "." {
			parent = ""
		}
		s := &a.professionalWorkspace
		if s.path == parent && s.loaded {
			for i, entry := range s.ordered {
				if entry.Path == row.Entry.Path {
					s.selected = i
					s.focusSelection = true
					chosen := i
					if s.viewMode == professionalWorkspaceGridView {
						chosen = i / max(s.gridColumns, 1)
						s.gridRow = chosen
						s.list.Selected = &s.gridRow
					} else {
						s.list.Selected = &s.selected
					}
					s.list.Choose(chosen)
					s.list.ScrollIntoView(chosen)
					redraw()
					return
				}
			}
		}
		a.requestProfessionalWorkspaceDirSelected(parent, false, row.Entry.Path)
		redraw()
		return
	}
	s := &a.professionalWorkspace
	if s.tree.expanded == nil {
		s.tree.expanded = map[string]bool{}
	}
	s.tree.expanded[row.Entry.Path] = true
	a.ensureProfessionalWorkspaceTreeDir(row.Entry.Path)
	a.rebuildProfessionalWorkspaceTreeRows()
	a.navigateProfessionalWorkspace(row.Entry.Path)
}

func (a *app) clearProfessionalWorkspaceTreeError(relative string) {
	if a.professionalWorkspace.tree.errors != nil {
		delete(a.professionalWorkspace.tree.errors, relative)
	}
}

func (a *app) refreshProfessionalWorkspaceTree() {
	s := &a.professionalWorkspace
	if !s.treeOpen || s.tree.loading[""] {
		return
	}
	paths := []string{""}
	for _, row := range s.tree.rows {
		if !row.Root && row.Entry.IsDir && row.Expanded {
			paths = append(paths, row.Entry.Path)
		}
	}
	a.requestProfessionalWorkspaceTreeDirs(paths)
	a.rebuildProfessionalWorkspaceTreeRows()
	redraw()
}

func normalizeProfessionalWorkspacePath(value string) (string, bool) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	value = strings.Trim(value, "/")
	if value == "" || value == "." {
		return "", true
	}
	clean := path.Clean(value)
	if clean == "." {
		return "", true
	}
	if clean != value || clean == ".." || strings.HasPrefix(clean, "../") || !validCodeManagedPath(clean) {
		return "", false
	}
	return clean, true
}

func (a *app) navigateProfessionalWorkspace(relative string) {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	normalized, ok := normalizeProfessionalWorkspacePath(relative)
	if !ok {
		a.notify("error", tr("Invalid folder path"), tr("Enter a folder inside this repository."))
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	a.requestProfessionalWorkspaceDir(normalized, false)
	if s.treeOpen {
		a.expandProfessionalWorkspaceTreePath(normalized)
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	redraw()
}

func (a *app) submitProfessionalWorkspacePath() {
	a.navigateProfessionalWorkspace(a.professionalWorkspace.pathInput)
}

func (a *app) refreshProfessionalWorkspace() {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	a.syncProfessionalWorkspaceIdentity()
	s := &a.professionalWorkspace
	a.requestProfessionalWorkspaceDir(s.path, true)
	if s.treeOpen {
		a.clearProfessionalWorkspaceTreeError(s.path)
		a.requestProfessionalWorkspaceTreeDir(s.path)
	}
	redraw()
}

func (a *app) openProfessionalWorkspaceEditor() {
	if a.state != stateReady || a.snapshot.Root == "" {
		return
	}
	a.professionalWorkspace.active = false
	a.setWorkspaceTab(sectionCode)
	a.ensureCodeFiles()
	redraw()
}

func (a *app) openProfessionalWorkspaceEntry(entry professionalWorkspaceEntry) {
	if entry.IsDir {
		a.navigateProfessionalWorkspace(entry.Path)
		return
	}
	a.openProfessionalWorkspaceFile(entry)
}

func (a *app) openProfessionalWorkspaceFile(entry professionalWorkspaceEntry) {
	if entry.IsDir || entry.Path == "" {
		return
	}
	a.professionalWorkspace.active = false
	a.openGitFileInBuiltInEditor(a.snapshot.Root, entry.Path)
}

func (a *app) openProfessionalWorkspaceSelected() {
	s := &a.professionalWorkspace
	if s.selected < 0 || s.selected >= len(s.ordered) {
		return
	}
	a.openProfessionalWorkspaceEntry(s.ordered[s.selected])
}

func (a *app) selectProfessionalWorkspaceEntry(index, columns int) {
	s := &a.professionalWorkspace
	if index < 0 || index >= len(s.ordered) {
		return
	}
	s.selected = index
	if columns > 0 {
		s.gridRow = index / columns
		s.list.Choose(s.gridRow)
	} else {
		s.list.Choose(index)
	}
	redraw()
}

func (a *app) setProfessionalWorkspaceSort(field professionalWorkspaceSort) {
	s := &a.professionalWorkspace
	if s.sort == field {
		s.descending = !s.descending
	} else {
		s.sort = field
		s.descending = false
	}
	a.sortProfessionalWorkspaceEntries()
	redraw()
}

func (a *app) setProfessionalWorkspaceViewMode(mode professionalWorkspaceViewMode) {
	s := &a.professionalWorkspace
	if s.viewMode == mode {
		return
	}
	s.viewMode = mode
	s.focusSelection = s.selected >= 0
	s.list.Key = nil
	if mode == professionalWorkspaceGridView && s.selected < 0 {
		s.gridRow = -1
	}
	redraw()
}

func (a *app) syncProfessionalWorkspaceForView() {
	a.syncProfessionalWorkspaceIdentity()
	a.syncProfessionalWorkspaceStatusCache()
	if a.professionalWorkspace.orderDirty {
		a.sortProfessionalWorkspaceEntries()
	}
}

func (a *app) syncProfessionalWorkspaceStatusCache() {
	s := &a.professionalWorkspace
	if s.statusSnapshot == a.snapshotSeq && s.statusCount == len(a.snapshot.Files) {
		return
	}
	s.statusSnapshot = a.snapshotSeq
	s.statusCount = len(a.snapshot.Files)
	files := make(map[string]repository.File, len(a.snapshot.Files))
	dirs := make(map[string]professionalWorkspaceStatus)
	for _, file := range a.snapshot.Files {
		if file.Path == "" {
			continue
		}
		files[file.Path] = file
		status := professionalWorkspaceStatusForFile(file)
		if status == professionalWorkspaceStatusNone {
			continue
		}
		dir := path.Dir(file.Path)
		for dir != "." && dir != "/" && dir != "" {
			if status > dirs[dir] {
				dirs[dir] = status
			}
			dir = path.Dir(dir)
		}
	}
	s.statusFiles = files
	s.statusDirs = dirs
	s.orderDirty = true
}

func professionalWorkspaceStatusForFile(file repository.File) professionalWorkspaceStatus {
	switch {
	case file.HasMergeConflicts || file.JJConflict:
		return professionalWorkspaceStatusConflict
	case file.Status == "??" || (!file.Tracked && file.Added):
		return professionalWorkspaceStatusUntracked
	case file.Added || strings.Contains(file.Status, "A"):
		return professionalWorkspaceStatusAdded
	case file.Deleted || strings.Contains(file.Status, "D"):
		return professionalWorkspaceStatusDeleted
	case file.Staged || file.Unstaged || strings.TrimSpace(file.Status) != "":
		return professionalWorkspaceStatusModified
	}
	return professionalWorkspaceStatusNone
}

func professionalWorkspaceStatusColor(theme *ui.Theme, status professionalWorkspaceStatus) st.Color {
	switch status {
	case professionalWorkspaceStatusConflict, professionalWorkspaceStatusDeleted:
		return theme.Danger
	case professionalWorkspaceStatusAdded:
		return theme.Success
	case professionalWorkspaceStatusModified, professionalWorkspaceStatusUntracked:
		return theme.Warning
	}
	return theme.TextMuted
}

func (a *app) professionalWorkspaceStatusFor(entry professionalWorkspaceEntry) professionalWorkspaceStatus {
	s := &a.professionalWorkspace
	if entry.IsDir {
		return s.statusDirs[entry.Path]
	}
	if file, ok := s.statusFiles[entry.Path]; ok {
		return professionalWorkspaceStatusForFile(file)
	}
	return professionalWorkspaceStatusNone
}

func (a *app) sortProfessionalWorkspaceEntries() {
	s := &a.professionalWorkspace
	a.syncProfessionalWorkspaceStatusCache()
	selectedPath := ""
	if s.selected >= 0 && s.selected < len(s.ordered) {
		selectedPath = s.ordered[s.selected].Path
	}
	ordered := make([]professionalWorkspaceEntry, len(s.entries))
	copy(ordered, s.entries)
	for i := range ordered {
		ordered[i].Status = a.professionalWorkspaceStatusFor(ordered[i])
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		left, right := ordered[i], ordered[j]
		if left.IsDir != right.IsDir {
			return left.IsDir
		}
		cmp := 0
		switch s.sort {
		case professionalWorkspaceSortSize:
			if left.Size < right.Size {
				cmp = -1
			} else if left.Size > right.Size {
				cmp = 1
			} else {
				cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
			}
		case professionalWorkspaceSortStatus:
			if left.Status < right.Status {
				cmp = -1
			} else if left.Status > right.Status {
				cmp = 1
			} else {
				cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
			}
		default:
			cmp = strings.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name))
		}
		if s.descending {
			cmp = -cmp
		}
		return cmp < 0
	})
	s.ordered = ordered
	s.orderDirty = false
	s.selected = -1
	if selectedPath != "" {
		for i, entry := range ordered {
			if entry.Path == selectedPath {
				s.selected = i
				break
			}
		}
	}
	if s.viewMode == professionalWorkspaceListView && s.selected < 0 && len(ordered) > 0 {
		s.selected = 0
	}
}

func (a *app) professionalWorkspaceRootName() string {
	root := a.snapshot.Root
	if root == "" {
		return ""
	}
	if a.location.IsRemote() {
		name := path.Base(strings.TrimSuffix(root, "/"))
		if name == "." || name == "/" || name == "" {
			return root
		}
		return name
	}
	name := filepath.Base(filepath.Clean(root))
	if name == "." || name == string(filepath.Separator) || name == "" {
		return root
	}
	return name
}

func professionalWorkspaceSize(entry professionalWorkspaceEntry) string {
	if entry.IsDir || entry.Size < 0 {
		return ""
	}
	size := float64(entry.Size)
	switch {
	case entry.Size < 1024:
		return fmt.Sprintf("%d B", entry.Size)
	case entry.Size < 1024*1024:
		return fmt.Sprintf("%.1f KB", size/1024)
	case entry.Size < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", size/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", size/(1024*1024*1024))
	}
}

func professionalWorkspaceNameColumnStyle() st.Attr {
	return st.Of(st.Width(600), st.MinWidth(96), st.Shrink(1))
}

func professionalWorkspaceSizeColumnStyle() st.Attr {
	return st.Of(st.Width(200), st.MinWidth(64), st.Shrink(1))
}

func professionalWorkspaceLockColumnStyle() st.Attr {
	return st.Of(st.Width(200), st.MinWidth(64), st.Shrink(1))
}

func professionalWorkspaceStatusColumnStyle() st.Attr {
	return st.Of(st.Grow(1), st.Basis(0), st.MinWidth(72))
}

func (a *app) professionalWorkspaceEntryMenu(m *ui.Menu, entry professionalWorkspaceEntry, services uiServices) {
	if entry.Path == "" {
		return
	}
	if entry.IsDir {
		m.Item(tr("Open folder")).OnClick(a.on(func() { a.navigateProfessionalWorkspace(entry.Path) }))
	} else {
		m.Item(tr("Open in built-in editor")).OnClick(a.on(func() { a.openProfessionalWorkspaceFile(entry) }))
	}
	m.Item(tr("Show in file manager")).OnClick(a.on(func() {
		source := 0
		if entry.IsDir {
			source = -1
		}
		a.openCodeItemInExplorer(fileTreeRow{source: source, path: entry.Path, name: entry.Name})
	}))
	m.Separator()
	a.codeCopyPathItems(m, entry.Path, services)
	m.Separator()
	m.Item(tr("Refresh")).OnClick(a.on(a.refreshProfessionalWorkspace))
}

func (a *app) professionalWorkspaceView() {
	a.syncProfessionalWorkspaceForView()
	a.ensureProfessionalWorkspaceLoaded()
	ui.Column().Style(st.Grow(1), st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.MinHeight(0),
		st.Padding(10, 20, 10, 20)).Children(a.professionalWorkspaceMain)
}

func (a *app) ensureProfessionalWorkspaceLoaded() {
	s := &a.professionalWorkspace
	if a.state != stateReady || !s.active || s.loaded || s.loading {
		return
	}
	a.requestProfessionalWorkspaceDir(s.path, false)
}

func (a *app) professionalWorkspaceMain() {
	ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.MinHeight(0)).Children(func() {
		a.professionalWorkspacePathBar()
		ui.Show(live(func() bool { return a.professionalWorkspace.viewMode == professionalWorkspaceListView }), a.professionalWorkspaceTableHeader)
		ui.Show(liveBool(func() bool { return a.professionalWorkspace.truncated }), func() {
			ui.Text(trf("Showing the first %d entries in this folder", professionalWorkspaceDirLimit)).
				Style(smallText(1), st.TextColor(st.Palette.Warning), st.Padding(2, 8))
		})
		a.professionalWorkspaceBody()
	})
}

func (a *app) professionalWorkspacePathBar() {
	host := ui.Column().Style(st.Width(st.Fill), st.MinWidth(0), st.NoShrink(true))
	size := host.Size()
	host.Children(func() {
		ui.DynamicOn(func() bool { width := size.Get().Width; return width > 0 && width < 600 }, func(compact bool) {
			row := func(children func()) {
				ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspacePathBarHeight), st.MinHeight(professionalWorkspacePathBarHeight),
					st.Align(st.Center), st.Gap(8), st.Padding(0, 8), st.Background(st.Palette.Surface),
					st.BorderWidth(1), st.BorderColor(st.Palette.Border), cornerRadius(4)).Children(children)
			}
			if compact {
				ui.Column().Style(st.Width(st.Fill), st.MinWidth(0), st.Gap(4)).Children(func() {
					row(a.professionalWorkspacePathFields)
					row(func() { ui.Spacer(); a.professionalWorkspacePathActions() })
				})
				return
			}
			row(func() { a.professionalWorkspacePathFields(); a.professionalWorkspacePathActions() })
		})
	})
}

func (a *app) professionalWorkspacePathFields() {
	s := &a.professionalWorkspace
	ui.DynamicOn(liveBool(func() bool { return s.treeOpen }), func(open bool) {
		label := "Show directory tree"
		if open {
			label = "Hide directory tree"
		}
		button := flatToggleIconButton(label, label, paneExpandedIcon, 14, 4,
			func() bool { return s.treeOpen }, a.toggleParityDirectory)
		button.Style(st.Width(40), st.Height(30), st.NoShrink(true))
	})
	ui.Text(tr("Path")).Style(smallText(1), st.TextColor(st.Palette.TextMuted), st.NoShrink(true))
	a.professionalWorkspaceBreadcrumbs()
	field := textInput(bind(&s.pathInput))
	field.Placeholder(tr("Enter a folder path"))
	field.OnSubmit(handler(a.submitProfessionalWorkspacePath))
	recordedField(field.Element).Label(tr("Path")).Style(st.Width(180), st.MinWidth(70), st.Height(28), st.Shrink(1))
}

func (a *app) professionalWorkspacePathActions() {
	s := &a.professionalWorkspace
	flatIconButton("Refresh", "Refresh", refreshIcon, 14, 4,
		func() bool { return s.loading }, a.refreshProfessionalWorkspace).
		Style(st.Width(40), st.Height(30), st.NoShrink(true))
	editor := navButtonBase().Label(tr("Editor")).Tooltip(tr("Open in editor"))
	editor.Style(st.Height(30), st.Padding(0, 8), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center),
		st.Gap(4), st.Hover(st.Background(st.Palette.SurfaceHover)))
	editor.OnClick(handler(a.openProfessionalWorkspaceEditor))
	editor.Children(func() {
		ui.Icon(fileCodeIcon).Style(st.FontSize(13), st.TextColor(st.Palette.Text))
		ui.Text(tr("Editor")).Style(st.SingleLine(true))
	})
	flatToggleIconButton("Grid view", "Grid view", heatGridIcon, 14, 4,
		func() bool { return s.viewMode == professionalWorkspaceGridView },
		func() { a.setProfessionalWorkspaceViewMode(professionalWorkspaceGridView) }).
		Style(st.Width(40), st.Height(30), st.NoShrink(true))
	flatToggleIconButton("List view", "List view", contributorListIcon, 14, 4,
		func() bool { return s.viewMode == professionalWorkspaceListView },
		func() { a.setProfessionalWorkspaceViewMode(professionalWorkspaceListView) }).
		Style(st.Width(40), st.Height(30), st.NoShrink(true))
}

func (a *app) professionalWorkspaceBreadcrumbs() {
	s := &a.professionalWorkspace
	root := a.professionalWorkspaceRootName()
	if root == "" {
		root = tr("Workspace")
	}
	ui.DynamicOn(live(func() string { return s.path }), func(current string) {
		type crumb struct {
			name string
			path string
		}
		crumbs := []crumb{{name: root, path: ""}}
		prefix := ""
		for _, part := range strings.Split(current, "/") {
			if part == "" {
				continue
			}
			prefix = joinCodePath(prefix, part)
			crumbs = append(crumbs, crumb{name: part, path: prefix})
		}
		ui.Row().Style(st.Grow(1), st.Basis(0), st.MinWidth(0), st.Align(st.Center), st.Gap(2), st.Overflow(st.Clip)).Children(func() {
			for i, item := range crumbs {
				if i > 0 {
					ui.Icon(chevronRightIcon).Style(st.FontSize(10), st.TextColor(st.Palette.TextMuted), st.NoShrink(true))
				}
				item := item
				button := navButtonBase().Label(item.name).Tooltip(item.path)
				button.Style(st.Height(24), st.Padding(0, 6), st.NoShrink(true), st.Align(st.Center), st.Justify(st.Center),
					st.Hover(st.Background(st.Palette.SurfaceHover)))
				button.OnClick(handler(func() { a.navigateProfessionalWorkspace(item.path) }))
				button.Children(func() { ui.Text(item.name).Style(st.SingleLine(true)) })
			}
		})
	})
}

func (a *app) professionalWorkspaceTableHeader() {
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceTableHeader), st.MinHeight(professionalWorkspaceTableHeader),
		st.Align(st.Stretch), st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border)).Children(func() {
		a.professionalWorkspaceHeaderCell("Name", professionalWorkspaceNameColumnStyle(), professionalWorkspaceSortName, true)
		a.professionalWorkspaceHeaderCell("Size", professionalWorkspaceSizeColumnStyle(), professionalWorkspaceSortSize, true)
		a.professionalWorkspaceHeaderCell("Locked by", professionalWorkspaceLockColumnStyle(), professionalWorkspaceSortName, false)
		a.professionalWorkspaceHeaderCell("Status", professionalWorkspaceStatusColumnStyle(), professionalWorkspaceSortStatus, true)
	})
}

func (a *app) professionalWorkspaceHeaderCell(label string, width st.Attr, field professionalWorkspaceSort, sortable bool) {
	if !sortable {
		ui.Row().Style(width, st.Height(professionalWorkspaceTableHeader), st.Padding(0, 8), st.Align(st.Center)).Children(func() {
			ui.Text(tr(label)).Style(st.SingleLine(true), st.Grow(1), st.MinWidth(0), smallText(1), st.TextColor(st.Palette.TextMuted))
		})
		return
	}
	cell := navButtonBase().Label(tr(label)).Tooltip(tr(label))
	cell.Style(width, st.Height(professionalWorkspaceTableHeader), st.Padding(0, 8), st.Align(st.Center),
		st.NoShrink(false), st.Hover(st.Background(st.Palette.SurfaceHover)))
	cell.OnClick(handler(func() { a.setProfessionalWorkspaceSort(field) }))
	cell.Children(func() {
		ui.Row().Style(st.Width(st.Fill), st.Align(st.Center), st.Gap(4), st.MinWidth(0)).Children(func() {
			ui.Text(tr(label)).Style(st.SingleLine(true), st.Grow(1), st.MinWidth(0), smallText(1), st.TextColor(st.Palette.TextMuted))
			ui.Show(liveBool(func() bool { return a.professionalWorkspace.sort == field }), func() {
				ui.Icon(live(func() *ui.SVG {
					if a.professionalWorkspace.descending {
						return sortDescendingIcon
					}
					return sortAscendingIcon
				})).Style(st.FontSize(11), st.TextColor(st.Palette.Accent), st.NoShrink(true))
			})
		})
	})
}

func (a *app) professionalWorkspaceBody() {
	s := &a.professionalWorkspace
	type bodyState struct {
		loading bool
		err     string
		empty   bool
		grid    bool
	}
	ui.DynamicOn(live(func() bodyState {
		return bodyState{
			loading: s.loading && len(s.ordered) == 0,
			err:     s.err,
			empty:   !s.loading && s.err == "" && len(s.ordered) == 0,
			grid:    s.viewMode == professionalWorkspaceGridView,
		}
	}), func(state bodyState) {
		switch {
		case state.loading:
			loadingPane("Loading files", "Loading files…")
		case state.err != "":
			ui.Column().Style(st.Grow(1), st.Align(st.Center), st.Justify(st.Center), st.Gap(8), st.Padding(8)).Children(func() {
				ui.Text(tr("The file list could not be read.")).Style(st.FontWeight(st.Bold), st.TextAlign(st.Center))
				ui.Text(state.err).Style(st.TextColor(st.Palette.Danger), st.TextAlign(st.Center))
				navButton(tr("Try again")).OnClick(handler(a.refreshProfessionalWorkspace))
			})
		case state.empty:
			listSearchEmpty("This folder is empty")
		case state.grid:
			a.professionalWorkspaceGrid()
		default:
			a.professionalWorkspaceList()
		}
	})
}

func (a *app) professionalWorkspaceList() {
	s := &a.professionalWorkspace
	services := currentServices()
	s.list.Selected = &s.selected
	s.list.RowHighlighted = nil
	s.list.Key = nil
	s.list.KeepPlace = true
	s.list.Chosen = func(index int) { s.selected = index }
	s.list.Label = func(index int) string {
		if index < 0 || index >= len(s.ordered) {
			return ""
		}
		return s.ordered[index].Path
	}
	list := appList(&s.list,
		func() []professionalWorkspaceEntry { return s.ordered },
		func(entry professionalWorkspaceEntry) string { return entry.Path },
		func(item professionalWorkspaceEntry, row ui.ListRow) {
			a.professionalWorkspaceListRow(item, row, services)
		})
	list.RowHeight(professionalWorkspaceListRowHeight)
	list.Label(tr("Workspace files")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
	if s.focusSelection && s.selected >= 0 {
		s.list.ScrollIntoView(s.selected)
		s.focusSelection = false
	}
	list.OnActivate(safeEvent(func(entry professionalWorkspaceEntry) {
		handler(func() { a.openProfessionalWorkspaceEntry(entry) })()
	}))
}

func (a *app) professionalWorkspaceListRow(item professionalWorkspaceEntry, row ui.ListRow, services uiServices) {
	row.Element().Style(st.Height(professionalWorkspaceListRowHeight), st.MinHeight(professionalWorkspaceListRowHeight), st.Width(st.Fill))
	row.Element().OnClick(handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) }))
	row.Element().ObserveInput(safeEvent(func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 1 {
			handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) })()
		}
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Clicks == 2 {
			handler(func() { a.openProfessionalWorkspaceEntry(item) })()
		}
	}))
	row.Element().PopoverMenu(safeEvent(func(m *ui.Menu) {
		handler(func() { a.selectProfessionalWorkspaceEntry(row.Index(), 0) })()
		a.professionalWorkspaceEntryMenu(m, item, services)
	}))
	// Keep the same four tracks and cell insets as the header at every width.
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceListRowHeight), st.Align(st.Center)).Children(func() {
		ui.Row().Style(professionalWorkspaceNameColumnStyle(), st.Align(st.Center), st.Padding(0, 8), st.Gap(6)).Children(func() {
			if item.IsDir {
				ui.Icon(folderIcon).Style(st.FontSize(15), st.TextColor(st.Palette.Accent), st.NoShrink(true))
			} else {
				fileTypeMark(item.Path, 14, row.Selected)
			}
			ui.Text(item.Name).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…")).Tooltip(item.Path)
		})
		ui.Text(professionalWorkspaceSize(item)).Style(professionalWorkspaceSizeColumnStyle(), st.Padding(0, 8),
			st.SingleLine(true), st.TextColor(st.Palette.TextMuted))
		ui.Text(item.Lock).Style(professionalWorkspaceLockColumnStyle(), st.Padding(0, 8), st.SingleLine(true), st.TextColor(st.Palette.TextMuted))
		ui.Text(tr(item.Status.label())).Style(professionalWorkspaceStatusColumnStyle(), st.Padding(0, 8), st.SingleLine(true),
			themed(func(t *ui.Theme) st.Attr { return st.TextColor(professionalWorkspaceStatusColor(t, item.Status)) }))
	})
}

type professionalWorkspaceGridRow struct {
	Start   int
	Entries []professionalWorkspaceEntry
}

type professionalWorkspaceGridKey struct {
	Start int
	First string
}

func professionalWorkspaceGridRows(entries []professionalWorkspaceEntry, columns int) []professionalWorkspaceGridRow {
	if columns < 1 {
		columns = 1
	}
	rows := make([]professionalWorkspaceGridRow, 0, (len(entries)+columns-1)/columns)
	for start := 0; start < len(entries); start += columns {
		end := min(start+columns, len(entries))
		rows = append(rows, professionalWorkspaceGridRow{Start: start, Entries: entries[start:end]})
	}
	return rows
}

func (a *app) professionalWorkspaceGrid() {
	s := &a.professionalWorkspace
	services := currentServices()
	host := ui.Column().Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.MinWidth(0))
	size := host.Size()
	host.Children(func() {
		ui.DynamicOn(live(func() int {
			width := size.Get().Width
			if width <= 0 {
				width = 900
			}
			columns := int((width + professionalWorkspaceGridGap) / (professionalWorkspaceGridCardWidth + professionalWorkspaceGridGap))
			return max(1, min(columns, 8))
		}), func(columns int) {
			if s.gridColumns != columns && s.selected >= 0 {
				s.focusSelection = true
			}
			s.gridColumns = columns
			if s.selected >= 0 {
				s.gridRow = s.selected / columns
			}
			s.list.Selected = &s.gridRow
			s.list.Label = nil
			s.list.RowHighlighted = func(int) bool { return false }
			s.list.Key = nil
			s.list.KeepPlace = true
			s.list.Chosen = func(row int) {
				if row < 0 {
					return
				}
				index := row * columns
				if index >= 0 && index < len(s.ordered) {
					s.selected = index
				}
			}
			list := appList(&s.list,
				func() []professionalWorkspaceGridRow { return professionalWorkspaceGridRows(s.ordered, columns) },
				func(row professionalWorkspaceGridRow) professionalWorkspaceGridKey {
					first := ""
					if len(row.Entries) > 0 {
						first = row.Entries[0].Path
					}
					return professionalWorkspaceGridKey{Start: row.Start, First: first}
				},
				func(row professionalWorkspaceGridRow, listed ui.ListRow) {
					a.professionalWorkspaceGridRow(row, listed, columns, services)
				})
			// ScrollIntoView uses the estimated top of an unmounted row. A
			// text-line estimate can put a distant grid row inside the viewport.
			list.RowHeight(professionalWorkspaceGridRowHeight)
			list.Label(tr("Workspace files")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
			list.SelectionColor(st.Transparent)
			if s.focusSelection && s.selected >= 0 {
				list.ScrollTo(s.gridRow, st.Center)
				s.focusSelection = false
			}
			// Shrinking the viewport need not change the column count, so
			// the grid above is not necessarily rebuilt on a resize.
			ui.Watch(func() float32 { return size.Get().Height }, func(height, previous float32) {
				if height > 0 && height < previous && s.selected >= 0 && s.selected < len(s.ordered) {
					list.ScrollTo(s.selected/columns, 0)
				}
			})
			list.OnActivate(safeEvent(func(row professionalWorkspaceGridRow) {
				handler(func() {
					if s.selected >= 0 && s.selected < len(s.ordered) {
						a.openProfessionalWorkspaceEntry(s.ordered[s.selected])
						return
					}
					if len(row.Entries) > 0 {
						a.openProfessionalWorkspaceEntry(row.Entries[0])
					}
				})()
			}))
		})
	})
}

func (a *app) professionalWorkspaceGridRow(row professionalWorkspaceGridRow, listed ui.ListRow, columns int, services uiServices) {
	listed.Element().Style(st.Height(professionalWorkspaceGridRowHeight), st.MinHeight(professionalWorkspaceGridRowHeight), st.Width(st.Fill))
	ui.Row().Style(st.Width(st.Fill), st.Align(st.Start), st.Gap(professionalWorkspaceGridGap)).Children(func() {
		for i, entry := range row.Entries {
			a.professionalWorkspaceGridCard(entry, row.Start+i, columns, services)
		}
	})
}

func (a *app) professionalWorkspaceGridCard(entry professionalWorkspaceEntry, index, columns int, services uiServices) {
	s := &a.professionalWorkspace
	selected := func() bool { return s.selected == index }
	card := ui.ButtonBase().Label(entry.Name).Tooltip(entry.Path)
	card.Style(st.Width(professionalWorkspaceGridCardWidth), st.Height(professionalWorkspaceGridCardHeight),
		st.Padding(8), st.Gap(6), st.Align(st.Center), st.Justify(st.Center), st.BorderWidth(1),
		st.BorderColor(st.Transparent), cornerRadius(4), st.Background(st.Transparent),
		st.Hover(st.Background(st.Palette.SurfaceHover)), st.Dynamic(func() st.Attr {
			trackUI()
			if selected() {
				return st.Of(st.Background(st.Palette.Accent.Alpha(0.16)), st.BorderColor(st.Palette.Accent))
			}
			return st.Attr{}
		}))
	card.OnClick(handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) }))
	card.ObserveInput(safeEvent(func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 1 {
			handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) })()
		}
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Clicks == 2 {
			handler(func() { a.openProfessionalWorkspaceEntry(entry) })()
		}
	}))
	card.PopoverMenu(safeEvent(func(m *ui.Menu) {
		handler(func() { a.selectProfessionalWorkspaceEntry(index, columns) })()
		a.professionalWorkspaceEntryMenu(m, entry, services)
	}))
	card.Children(func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.MinWidth(0), st.Align(st.Center), st.Justify(st.Center), st.Gap(6)).Children(func() {
			if entry.IsDir {
				ui.Icon(folderIcon).Style(st.FontSize(28), st.TextColor(st.Palette.Accent))
			} else {
				fileTypeMark(entry.Path, 28, selected)
			}
			ui.Text(entry.Name).Style(st.Width(st.Fill), st.MinWidth(0), st.SingleLine(true), st.TextAlign(st.Center)).Tooltip(entry.Name)
		})
		if entry.Status != professionalWorkspaceStatusNone {
			ui.Box().Label(tr(entry.Status.label())).Tooltip(tr(entry.Status.label())).PassThrough(true).
				Style(st.Position(st.Absolute), st.Top(16), st.Right(28), st.Width(8), st.Height(8), cornerRadius(4),
					themed(func(t *ui.Theme) st.Attr { return st.Background(professionalWorkspaceStatusColor(t, entry.Status)) }))
		}
	})
}

func (a *app) professionalWorkspaceTreePane() {
	s := &a.professionalWorkspace
	pane := ui.Column().Role(ui.RoleRegion).Label(tr("Directory tree")).Style(st.Width(st.Fill), st.MinWidth(0), st.Height(st.Fill), st.MinHeight(0),
		st.Background(st.Palette.Surface), st.BorderWidth(0, 1, 0, 0), st.BorderColor(st.Palette.Border))
	size := pane.Size()
	ui.Watch(func() float32 { return size.Get().Width }, func(width, _ float32) {
		if width > 0 && width != s.treeWidth {
			s.treeWidth = width
			redraw()
		}
	})
	pane.Children(func() {
		ui.Row().Style(st.Width(st.Fill), st.Height(34), st.MinHeight(34), st.Align(st.Center), st.Padding(0, 8),
			st.Gap(6), st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border)).Children(func() {
			ui.Icon(folderIcon).Style(st.FontSize(14), st.TextColor(st.Palette.TextMuted), st.NoShrink(true))
			ui.Text(tr("Directory tree")).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.FontWeight(st.Bold))
			flatIconButton("Refresh", "Refresh", refreshIcon, 13, 3,
				func() bool { return s.tree.loading[""] }, a.refreshProfessionalWorkspaceTree).
				Style(st.Width(28), st.Height(28), st.NoShrink(true))
		})
		a.professionalWorkspaceTreeBody()
	})
}

func (a *app) professionalWorkspaceTreeBody() {
	s := &a.professionalWorkspace
	type treeState struct {
		loading bool
		err     string
		rev     int
	}
	ui.DynamicOn(live(func() treeState {
		return treeState{
			loading: s.tree.loading[""] && len(s.tree.children[""]) == 0,
			err:     s.tree.errors[""],
			rev:     s.treeRevision,
		}
	}), func(state treeState) {
		switch {
		case state.loading:
			loadingPane("Loading files", "Loading files…")
		case state.err != "":
			ui.Column().Style(st.Grow(1), st.Align(st.Center), st.Justify(st.Center), st.Gap(8), st.Padding(8)).Children(func() {
				ui.Text(tr("The file list could not be read.")).Style(st.TextAlign(st.Center))
				ui.Text(state.err).Style(st.TextColor(st.Palette.Danger), st.TextAlign(st.Center))
				navButton(tr("Try again")).OnClick(handler(a.refreshProfessionalWorkspaceTree))
			})
		default:
			services := currentServices()
			s.tree.list.Selected = &s.tree.selected
			s.tree.list.Key = nil
			s.tree.list.KeepPlace = true
			s.tree.list.Chosen = func(index int) { s.tree.selected = index }
			list := appList(&s.tree.list,
				func() []professionalWorkspaceTreeRow { return s.tree.rows },
				func(row professionalWorkspaceTreeRow) string {
					if row.Root {
						return "\x00root"
					}
					return row.Entry.Path
				},
				func(row professionalWorkspaceTreeRow, listed ui.ListRow) {
					a.professionalWorkspaceTreeRow(row, listed, services)
				})
			list.Label(tr("Directory tree")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0), st.Gap(0))
			list.OnActivate(safeEvent(func(row professionalWorkspaceTreeRow) {
				handler(func() { a.openProfessionalWorkspaceTreeEntry(row) })()
			}))
		}
	})
}

func (a *app) professionalWorkspaceTreeRow(row professionalWorkspaceTreeRow, listed ui.ListRow, services uiServices) {
	listed.Element().Style(st.Height(professionalWorkspaceTreeRowHeight), st.MinHeight(professionalWorkspaceTreeRowHeight), st.Width(st.Fill))
	listed.Element().OnClick(handler(func() { a.openProfessionalWorkspaceTreeEntry(row) }))
	listed.Element().PopoverMenu(safeEvent(func(m *ui.Menu) {
		if row.Root {
			m.Item(tr("Refresh")).OnClick(a.on(a.refreshProfessionalWorkspaceTree))
			return
		}
		a.professionalWorkspaceEntryMenu(m, row.Entry, services)
	}))
	label := row.Entry.Name
	if row.Root {
		label = a.professionalWorkspaceRootName()
		if label == "" {
			label = tr("Workspace")
		}
	}
	ui.Row().Style(st.Width(st.Fill), st.Height(professionalWorkspaceTreeRowHeight), st.Align(st.Center),
		st.Padding(0, 6, 0, 6+float32(row.Depth)*professionalWorkspaceTreeIndentStep), st.Gap(4)).Children(func() {
		if !row.Root && row.Entry.IsDir {
			icon := chevronRightIcon
			if row.Expanded {
				icon = chevronDownIcon
			}
			chevron := flatIconButton("Open or close", "Open or close", icon, 11, 2, nil,
				func() { a.toggleProfessionalWorkspaceTreeDir(row.Entry.Path) })
			chevron.Style(st.Width(20), st.Height(20), st.NoShrink(true))
		}
		if row.Root {
			ui.Icon(folderOpenIcon).Style(st.FontSize(14), st.TextColor(st.Palette.Accent), st.NoShrink(true))
		} else if row.Entry.IsDir {
			ui.Icon(folderIcon).Style(st.FontSize(14), st.TextColor(st.Palette.Accent), st.NoShrink(true))
		} else {
			ui.Box().Style(st.Width(20), st.NoShrink(true))
			fileTypeMark(row.Entry.Path, 14, func() bool { return false })
		}
		ui.Text(label).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true)).Tooltip(row.Entry.Path)
		if row.Loading {
			ui.Spinner().Style(st.Width(12), st.Height(12), st.NoShrink(true))
		}
	})
}

func readProfessionalWorkspaceDir(ctx context.Context, client remoteWorkspaceClient, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	if ctx != nil && ctx.Err() != nil {
		return professionalWorkspaceDirResult{}, ctx.Err()
	}
	if root == "" {
		return professionalWorkspaceDirResult{}, fmt.Errorf("workspace root is empty")
	}
	if relative != "" && !validCodeManagedPath(relative) {
		return professionalWorkspaceDirResult{}, fmt.Errorf("invalid workspace path %q", relative)
	}
	if limit <= 0 {
		limit = professionalWorkspaceDirLimit
	}
	if client != nil {
		return readRemoteProfessionalWorkspaceDir(ctx, client, root, relative, limit)
	}
	return readLocalProfessionalWorkspaceDir(ctx, root, relative, limit)
}

func readLocalProfessionalWorkspaceDir(ctx context.Context, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	rootInfo, err := os.Stat(root)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	if !rootInfo.IsDir() {
		return professionalWorkspaceDirResult{}, fmt.Errorf("%s is not a directory", root)
	}
	filename := root
	if relative != "" {
		current := root
		for _, part := range strings.Split(relative, "/") {
			current = filepath.Join(current, filepath.FromSlash(part))
			info, statErr := os.Lstat(current)
			if statErr != nil {
				return professionalWorkspaceDirResult{}, statErr
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return professionalWorkspaceDirResult{}, fmt.Errorf("refusing symbolic link %q", relative)
			}
			if !info.IsDir() {
				return professionalWorkspaceDirResult{}, fmt.Errorf("%q is not a directory", relative)
			}
		}
		filename = current
	}
	entries, more, err := readDirUpTo(filename, limit)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	result := professionalWorkspaceDirResult{Truncated: more, Entries: make([]professionalWorkspaceEntry, 0, len(entries))}
	for _, entry := range entries {
		if ctx != nil && ctx.Err() != nil {
			return professionalWorkspaceDirResult{}, ctx.Err()
		}
		name := entry.Name()
		if name == "" || strings.EqualFold(name, ".git") || strings.EqualFold(name, ".jj") {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		result.Entries = append(result.Entries, professionalWorkspaceEntry{
			Name: name, Path: joinCodePath(relative, name), IsDir: info.IsDir(),
			Size: info.Size(), ModTime: info.ModTime(),
		})
	}
	return result, nil
}

func readRemoteProfessionalWorkspaceDir(ctx context.Context, client remoteWorkspaceClient, root, relative string, limit int) (professionalWorkspaceDirResult, error) {
	if !path.IsAbs(root) || strings.ContainsRune(root, '\x00') {
		return professionalWorkspaceDirResult{}, fmt.Errorf("invalid remote workspace root")
	}
	directory := root
	if relative != "" {
		var err error
		directory, err = remoteWorkspacePath(root, relative)
		if err != nil {
			return professionalWorkspaceDirResult{}, err
		}
		prefix := ""
		for _, part := range strings.Split(relative, "/") {
			if part == "" {
				continue
			}
			prefix = joinCodePath(prefix, part)
			filename, pathErr := remoteWorkspacePath(root, prefix)
			if pathErr != nil {
				return professionalWorkspaceDirResult{}, pathErr
			}
			info, statErr := remoteLstat(client, filename)
			if statErr != nil {
				return professionalWorkspaceDirResult{}, statErr
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return professionalWorkspaceDirResult{}, fmt.Errorf("refusing symbolic link %q", prefix)
			}
			if !info.IsDir() {
				return professionalWorkspaceDirResult{}, fmt.Errorf("%q is not a directory", prefix)
			}
		}
	} else {
		info, err := remoteLstat(client, root)
		if err != nil {
			return professionalWorkspaceDirResult{}, err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return professionalWorkspaceDirResult{}, fmt.Errorf("invalid remote workspace root")
		}
	}
	entries, err := client.ReadDir(directory)
	if err != nil {
		return professionalWorkspaceDirResult{}, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	truncated := false
	if len(entries) > limit {
		entries = entries[:limit]
		truncated = true
	}
	result := professionalWorkspaceDirResult{Truncated: truncated, Entries: make([]professionalWorkspaceEntry, 0, len(entries))}
	for _, info := range entries {
		if ctx != nil && ctx.Err() != nil {
			return professionalWorkspaceDirResult{}, ctx.Err()
		}
		name := info.Name()
		if name == "" || strings.EqualFold(name, ".git") || strings.EqualFold(name, ".jj") {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		result.Entries = append(result.Entries, professionalWorkspaceEntry{
			Name: name, Path: joinCodePath(relative, name), IsDir: info.IsDir(),
			Size: info.Size(), ModTime: info.ModTime(),
		})
	}
	return result, nil
}
