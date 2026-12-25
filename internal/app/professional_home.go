package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalRecentAll = iota
	professionalRecentFavorites
	professionalRecentGroups
	professionalRecentRecent
)

const (
	professionalManagerClone = iota
	professionalManagerOpen
	professionalManagerNew
)

const (
	professionalCloneHosted = iota
	professionalCloneGit
	professionalCloneSVN
)

const (
	professionalOpenRecent = iota
	professionalOpenPath
	professionalOpenFavorites
	professionalOpenGroups
)

const (
	professionalNewRepository = iota
	professionalNewTMR
)

const (
	professionalRecentRow = iota
	professionalRecentHeader
)

var (
	errProfessionalNewPathEmpty  = errors.New("empty local repository path")
	errProfessionalNewPathRemote = errors.New("remote local repository path")
)

// professionalRecentGroupLabels keeps the group order stable across views and
// matches the group numbers returned by professionalRecentGroup.
var professionalRecentGroupLabels = [4]string{
	"Pinned",
	"Worktrees",
	"Repositories",
	"Editor folders",
}

// professionalHomeState is the Home page's local UI state. It deliberately
// lives with the view instead of in app_state: it only concerns the picker
// surfaces on this page.
type professionalHomeState struct {
	recentView     *ui.Signal[int]
	classicHome    *ui.Signal[bool]
	managerOpen    *ui.Signal[bool]
	managerSection *ui.Signal[int]
	cloneTab       *ui.Signal[int]
	openView       *ui.Signal[int]
	newTab         *ui.Signal[int]
	groupCollapsed *ui.Signal[int]
	hostedSource   *ui.Signal[string]
	cloneAdvanced  *ui.Signal[bool]
	openType       *ui.Signal[int]
	openAlias      *ui.Signal[string]
	openGroup      *ui.Signal[string]
	openError      *ui.Signal[string]
	newOpen        *ui.Signal[bool]
	newPath        *ui.Signal[string]
	newName        *ui.Signal[string]
	newInit        *ui.Signal[bool]
	newError       *ui.Signal[string]
	cloneButton    ui.Element
	homeSearch     ui.Element
	managerSearch  ui.Element
	openPathInput  ui.Element
	cloneURLInput  ui.Element
}

func newProfessionalHomeState() *professionalHomeState {
	return &professionalHomeState{
		recentView:     ui.NewSignal(professionalRecentRecent),
		classicHome:    ui.NewSignal(false),
		managerOpen:    ui.NewSignal(false),
		managerSection: ui.NewSignal(professionalManagerClone),
		cloneTab:       ui.NewSignal(professionalCloneGit),
		openView:       ui.NewSignal(professionalOpenRecent),
		newTab:         ui.NewSignal(professionalNewRepository),
		groupCollapsed: ui.NewSignal(0),
		hostedSource:   ui.NewSignal(""),
		cloneAdvanced:  ui.NewSignal(false),
		openType:       ui.NewSignal(0),
		openAlias:      ui.NewSignal(""),
		openGroup:      ui.NewSignal("By repository type"),
		openError:      ui.NewSignal(""),
		newOpen:        ui.NewSignal(false),
		newPath:        ui.NewSignal(""),
		newName:        ui.NewSignal(""),
		newInit:        ui.NewSignal(true),
		newError:       ui.NewSignal(""),
	}
}

// professionalRecentItem is one line of the recent panel. Grouped mode adds
// headers between the ordinary repository rows.
type professionalRecentItem struct {
	kind   int
	header string
	count  int
	group  int
	key    recentHistoryKey
}

func professionalRecentGroup(repo recentRepository) int {
	switch {
	case repo.Pinned:
		return 0
	case repo.Worktree:
		return 1
	case repo.EditorOnly:
		return 3
	default:
		return 2
	}
}

// professionalRecentOrder returns the original history indices in the order
// the active recent view presents them. Every view is backed by the real
// recent history: Favorites uses the existing pinned flag and Groups groups
// the same entries by repository kind.
func (a *app) professionalRecentOrder(home *professionalHomeState) []int {
	a.syncRecent()
	view := professionalRecentAll
	if home != nil {
		view = home.recentView.Peek()
	}
	switch view {
	case professionalRecentFavorites:
		found := make([]int, 0, len(a.visibleRecent))
		for _, index := range a.visibleRecent {
			if index >= 0 && index < len(a.recentRepositories) && a.recentRepositories[index].Pinned {
				found = append(found, index)
			}
		}
		return found
	case professionalRecentGroups:
		groups := [4][]int{}
		for _, index := range a.visibleRecent {
			if index < 0 || index >= len(a.recentRepositories) {
				continue
			}
			group := professionalRecentGroup(a.recentRepositories[index])
			if home != nil && home.groupCollapsed != nil && home.groupCollapsed.Peek()&(1<<group) != 0 {
				continue
			}
			groups[group] = append(groups[group], index)
		}
		found := make([]int, 0, len(a.visibleRecent))
		for _, group := range groups {
			found = append(found, group...)
		}
		return found
	default:
		return append([]int(nil), a.visibleRecent...)
	}
}

func (a *app) syncProfessionalRecent(home *professionalHomeState) {
	order := a.professionalRecentOrder(home)
	if slices.Contains(order, a.selectedRecent) {
		return
	}
	a.selectedRecent = -1
	if len(order) > 0 {
		a.selectedRecent = order[0]
	}
}

func (a *app) professionalRecentItems(home *professionalHomeState) []professionalRecentItem {
	order := a.professionalRecentOrder(home)
	view := professionalRecentAll
	if home != nil {
		view = home.recentView.Peek()
	}
	if view != professionalRecentGroups {
		items := make([]professionalRecentItem, 0, len(order))
		for _, index := range order {
			repo := a.recentRepositories[index]
			items = append(items, professionalRecentItem{
				kind: professionalRecentRow,
				key:  recentKey(repo.Path, repo.EditorOnly),
			})
		}
		return items
	}
	groups := [4][]int{}
	for _, index := range a.visibleRecent {
		if index < 0 || index >= len(a.recentRepositories) {
			continue
		}
		repo := a.recentRepositories[index]
		group := professionalRecentGroup(repo)
		groups[group] = append(groups[group], index)
	}
	items := make([]professionalRecentItem, 0, len(a.visibleRecent)+len(groups))
	for group, indices := range groups {
		if len(indices) == 0 {
			continue
		}
		items = append(items, professionalRecentItem{
			kind:   professionalRecentHeader,
			header: professionalRecentGroupLabels[group],
			count:  len(indices),
			group:  group,
		})
		if home != nil && home.groupCollapsed != nil && home.groupCollapsed.Peek()&(1<<group) != 0 {
			continue
		}
		for _, index := range indices {
			repo := a.recentRepositories[index]
			items = append(items, professionalRecentItem{
				kind: professionalRecentRow,
				key:  recentKey(repo.Path, repo.EditorOnly),
			})
		}
	}
	return items
}

// professionalApplyAlias stores a user-given name for the repository and asks
// the window to apply it once the open has recorded the history entry.
func (a *app) professionalApplyAlias(path, alias string) {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return
	}
	clean := cleanRepoPath(path)
	if clean == "" {
		return
	}
	a.setRecentName(clean, alias)
	a.pendingRename = true
	a.pendingRenamePath = clean
	a.pendingRenameName = alias
}

func (a *app) professionalRecentHasFavorites() bool {
	return slices.ContainsFunc(a.recentRepositories, func(repo recentRepository) bool {
		return repo.Pinned
	})
}

func professionalNewRepositoryPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errProfessionalNewPathEmpty
	}
	if _, remote := canonicalRemoteReference(raw); remote {
		return "", errProfessionalNewPathRemote
	}
	if raw == "~" || strings.HasPrefix(raw, "~/") || strings.HasPrefix(raw, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		rest := strings.TrimLeft(raw[1:], `/\`)
		if rest == "" {
			raw = home
		} else {
			raw = filepath.Join(home, rest)
		}
	}
	return cleanRepoPath(raw), nil
}

func professionalExistingGit(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}

func (a *app) startProfessionalNewRepository(home *professionalHomeState) {
	if a.state == stateLoading {
		return
	}
	path, err := professionalNewRepositoryPath(home.newPath.Peek())
	switch {
	case errors.Is(err, errProfessionalNewPathEmpty):
		home.newError.Set(tr("Enter a local folder for the new repository."))
		return
	case errors.Is(err, errProfessionalNewPathRemote):
		home.newError.Set(tr("Remote addresses cannot be used for a new local repository."))
		return
	case err != nil:
		home.newError.Set(safeError(err))
		return
	}
	if _, remote := canonicalRemoteReference(path); remote {
		home.newError.Set(tr("Remote addresses cannot be used for a new local repository."))
		return
	}

	home.newError.Set("")
	home.newOpen.Set(true)
	initialize := true
	if home.newInit != nil {
		initialize = home.newInit.Peek()
	}
	a.professionalApplyAlias(path, home.newName.Peek())
	info, statErr := os.Stat(path)
	switch {
	case statErr == nil && !info.IsDir():
		home.newError.Set(tr("That path is a file. Choose a folder."))
		return
	case statErr == nil && professionalExistingGit(path):
		home.newOpen.Set(false)
		home.newError.Set("")
		a.path = path
		a.errMessage = ""
		a.offerInitPath = ""
		a.beginOpen()
		return
	case statErr == nil:
		if initialize {
			a.professionalInitAndOpen(home, path)
		} else {
			a.professionalOpenCreated(home, path, a.pickerOpenPolicy())
		}
		return
	case !errors.Is(statErr, os.ErrNotExist):
		home.newError.Set(safeError(statErr))
		return
	}

	creator, ok := a.opener.(workspaceFolderCreator)
	if !ok {
		home.newError.Set(tr("This window cannot create local folders."))
		return
	}
	a.errMessage = ""
	a.offerInitPath = ""
	a.createdFolderGitOfferPath = ""
	a.openingPreview = nil
	a.state = stateLoading
	a.generation++
	generation := a.generation
	go func() {
		defer a.recoverBackground()
		err := creator.CreateWorkspaceFolder(context.Background(), path)
		a.update(func() {
			if generation != a.generation {
				return
			}
			if err != nil {
				home.newOpen.Set(true)
				home.newError.Set(safeError(err))
				a.state = stateEmpty
				a.errMessage = ""
				return
			}
			if initialize {
				a.professionalInitAndOpen(home, path)
			} else {
				a.professionalOpenCreated(home, path, a.pickerOpenPolicy())
			}
		})
	}()
}

// professionalOpenCreated opens a folder that was created or already existed
// without initializing Git when the user asked not to initialize.
func (a *app) professionalOpenCreated(home *professionalHomeState, path string, policy openPolicy) {
	home.newOpen.Set(false)
	home.newError.Set("")
	a.path = path
	a.errMessage = ""
	a.offerInitPath = ""
	a.beginOpenWithPolicy(policy)
}

// professionalInitAndOpen initializes a local folder and then opens it. It
// runs the steps explicitly, as createWorkspaceFolder does, because opening
// replaces the welcome page and disposes its local signals.
func (a *app) professionalInitAndOpen(home *professionalHomeState, path string) {
	home.newError.Set("")
	home.newOpen.Set(true)
	a.errMessage = ""
	a.offerInitPath = ""
	a.createdFolderGitOfferPath = ""
	a.openingPreview = nil
	a.state = stateLoading
	a.generation++
	generation := a.generation
	go func() {
		defer a.recoverBackground()
		err := a.opener.Init(context.Background(), path)
		a.update(func() {
			if generation != a.generation {
				return
			}
			if err != nil {
				home.newOpen.Set(true)
				home.newError.Set(safeError(err))
				a.state = stateEmpty
				a.errMessage = ""
				return
			}
			home.newOpen.Set(false)
			a.path = path
			a.errMessage = ""
			a.offerInitPath = ""
			a.beginOpenWithPolicy(openGitOnly)
		})
	}()
}

func (a *app) professionalEntryBar(home *professionalHomeState) {
	ui.Row().Key("professional-home-entries").Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
		home.cloneButton = a.professionalEntryButton("Clone", "Clone repository", "Clone a remote repository", downloadIcon,
			func() bool { return a.cloneOpen }, func() { a.openCloneForm() })
		a.professionalEntryButton("Open", "Open repository", "Open a local folder or repository", folderOpenIcon,
			func() bool { return !home.newOpen.Peek() }, func() {
				home.newOpen.Set(false)
				if a.pickerPathFocus.Valid() {
					a.pickerPathFocus.Focus()
				}
			})
		a.professionalEntryButton("New", "New repository", "Create a new local Git repository", initRepoIcon,
			func() bool { return home.newOpen.Peek() }, func() {
				if home.newOpen.Peek() {
					home.newOpen.Set(false)
					home.newError.Set("")
					return
				}
				home.newError.Set("")
				home.newOpen.Set(true)
			})
	})
}

func (a *app) professionalEntryButton(label, accessible, tooltip string, icon *ui.SVG, selected func() bool, run func()) ui.Element {
	button := navButtonBase().Label(tr(accessible)).Tooltip(tr(tooltip)).Checked(liveBool(selected)).
		Style(s.Grow(1), s.MinWidth(0), s.Height(42), s.Padding(0, 8), s.Gap(7),
			s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), cornerRadius(8), classicBevel(true),
			restyled(func(t *ui.Theme) s.Attr {
				fill := a.homePanel(t, homeSurface(t))
				edge := homeLift(t.Border, homeSurface(t), t.Text, 1.5)
				if selected() {
					return s.Of(s.Background(a.homePanel(t, t.Accent.Alpha(0.16).Over(homeSurface(t)))),
						s.BorderColor(t.Accent.Alpha(0.55)), s.Hover(s.Background(t.Accent.Alpha(0.24).Over(homeSurface(t)))))
				}
				return s.Of(s.Background(fill), s.BorderColor(edge), s.Hover(s.Background(t.SurfaceHover)))
			}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(15), s.NoShrink(true), s.TextColor(s.Palette.Accent))
		ui.Text(tr(label)).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
	})
	button.OnClick(handler(run))
	return button
}

func (a *app) professionalNewRepositoryPanel(home *professionalHomeState) {
	ui.Column().Key("professional-new-repository").Style(s.Width(s.Fill), s.Padding(14), s.Gap(10),
		a.homeFill(homeSurface), s.BorderWidth(1), homeEdge(), cornerRadius(10), classicBevel(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(initRepoIcon).Style(s.FontSize(16), s.TextColor(s.Palette.Accent))
			ui.Text(tr("New local repository")).Style(s.FontSize(14), s.FontWeight(s.Bold), s.Grow(1))
			iconButton("Close new repository", "Close new repository", closeIcon, nil, func() {
				home.newOpen.Set(false)
				home.newError.Set("")
			})
		})
		ui.Text(tr("Create a Git repository in a local folder. The folder is created if needed.")).
			Style(smallText(1), s.TextColor(s.Palette.TextMuted))
		ui.Field(tr("Local repository path"), func() {
			input := textInput(bindFunc(home.newPath.Get, func(value string) {
				home.newPath.Set(value)
				home.newError.Set("")
			}))
			input.Placeholder(tr("~/Projects/new-repository"))
			input.OnSubmit(handler(func() { a.startProfessionalNewRepository(home) }))
			recordedField(input.Element).Label(tr("Local repository path")).Style(s.Width(s.Fill))
		}).Error(live(func() string { return home.newError.Get() }))
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			navButton(tr("Cancel")).OnClick(handler(func() {
				home.newOpen.Set(false)
				home.newError.Set("")
			}))
			navPrimaryButton(tr("Create repository")).Tooltip(tr("Create and open the local repository")).
				OnClick(handler(func() { a.startProfessionalNewRepository(home) }))
		})
	})
}

func (a *app) professionalRecentNav(home *professionalHomeState) {
	ui.Row().Key("professional-recent-nav").Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
		a.professionalRecentTab(home, "Recent", "Show recent repositories", professionalRecentAll)
		a.professionalRecentAction("Open…", "Open a folder or repository", folderOpenIcon, a.browse)
		a.professionalRecentTab(home, "Favorites", "Show pinned repositories", professionalRecentFavorites)
		a.professionalRecentTab(home, "Groups", "Group repositories by type", professionalRecentGroups)
	})
}

func (a *app) professionalRecentTab(home *professionalHomeState, label, tooltip string, view int) {
	active := func() bool { return home.recentView.Peek() == view }
	button := navButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).Checked(liveBool(active)).
		Style(s.Height(28), s.Padding(0, 10), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), cornerRadius(6),
			restyled(func(t *ui.Theme) s.Attr {
				if active() {
					return s.Of(s.Background(t.Accent.Alpha(0.18)), s.BorderColor(t.Accent.Alpha(0.55)),
						s.TextColor(t.Accent), s.Hover(s.Background(t.Accent.Alpha(0.24))))
				}
				return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(t.TextMuted),
					s.Hover(s.Background(t.SurfaceHover), s.TextColor(t.Text)))
			}))
	button.Children(func() {
		ui.Text(tr(label)).Style(s.FontSize(12), s.SingleLine(true))
	})
	button.OnClick(handler(func() {
		home.recentView.Set(view)
		a.syncProfessionalRecent(home)
		a.revealRecent = false
		redraw()
	}))
}

func (a *app) professionalRecentAction(label, tooltip string, icon *ui.SVG, run func()) {
	button := navButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).
		Style(s.Height(28), s.Padding(0, 10), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), cornerRadius(6),
			homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		ui.Text(tr(label)).Style(s.FontSize(12), s.SingleLine(true))
	})
	button.OnClick(handler(run))
}
