package app

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) professionalBranchDrawer() bool {
	return !a.settings.ClassicLayout && !a.jjMode() && a.professionalAuxSectionForView() == sectionBranches
}

// Drawer folds are separate from the optional grouping in the full branch page.
func professionalBranchFolderKey(prefix string) string { return "\x00professional-drawer/" + prefix }

func (a *app) arrangeProfessionalDrawerBranches(cache *branchGroups) {
	cache.shown, cache.folders = len(cache.locals), cache.folders[:0]
	pinned := a.pinnedBranches()
	isPinned := func(source int) bool { return slices.Contains(pinned, a.snapshot.Branches[source].Name) }
	slices.SortStableFunc(cache.locals, func(x, y int) int {
		switch px, py := isPinned(x), isPinned(y); {
		case px == py:
			return 0
		case px:
			return -1
		default:
			return 1
		}
	})
	rows := make([]int, 0, len(cache.locals))
	var appendLevel func([]int, string)
	appendLevel = func(sources []int, parent string) {
		groups := map[string][]int{}
		for _, source := range sources {
			name := a.snapshot.Branches[source].Name
			if parent == "" && isPinned(source) {
				continue
			}
			rest := strings.TrimPrefix(name, parent)
			if part, _, ok := strings.Cut(rest, "/"); ok {
				groups[parent+part] = append(groups[parent+part], source)
			}
		}
		placed := map[string]bool{}
		for _, source := range sources {
			name := a.snapshot.Branches[source].Name
			rest := strings.TrimPrefix(name, parent)
			part, _, hasChild := strings.Cut(rest, "/")
			if !hasChild || parent == "" && isPinned(source) {
				rows = append(rows, source)
				continue
			}
			prefix := parent + part
			if placed[prefix] {
				continue
			}
			placed[prefix] = true
			closed := a.branchTools.closed[professionalBranchFolderKey(prefix)]
			cache.folders = append(cache.folders, branchFolder{name: prefix, count: len(groups[prefix]), closed: closed})
			rows = append(rows, -len(cache.folders))
			if !closed {
				appendLevel(groups[prefix], prefix+"/")
			}
		}
	}
	appendLevel(cache.locals, "")
	cache.locals = append(cache.locals[:0], rows...)
}

func (a *app) toggleProfessionalBranchFolder(folder branchFolder) {
	a.setBranchFolderClosed(professionalBranchFolderKey(folder.name), !folder.closed)
}

func (a *app) professionalBranchFolderRow(folder branchFolder, row ui.ListRow) {
	element := ui.Row().Label(folder.name+"/").Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(7, 8))
	element.Children(func() {
		arrow := chevronDownIcon
		if folder.closed {
			arrow = chevronRightIcon
		}
		ui.Icon(arrow).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		ui.Text(folder.name[strings.LastIndex(folder.name, "/")+1:]).Style(s.Grow(1), s.SingleLine(true), s.FontWeight(s.Bold))
		ui.Text(strconv.Itoa(folder.count)).Style(s.TextColor(s.Palette.TextMuted))
	})
	element.Style(s.Padding(3, float32(6+12*strings.Count(folder.name, "/"))))
	element.OnClick(handler(func() {
		a.branchList.chooseRow(row.Index())
		a.branchList.Focus()
		a.toggleProfessionalBranchFolder(folder)
	}))
}

func (a *app) activateProfessionalDrawerBranch(branch repository.Branch) {
	// A virtual row may still receive a press while a new snapshot is arriving.
	// Resolve its complete ref again before requesting a checkout.
	current := repository.Branch{}
	for _, candidate := range a.snapshot.Branches {
		if candidate.Name == branch.Name {
			current = candidate
			break
		}
	}
	branch = current
	if branch.Name == "" || branch.Head || branch.DetachedHead || a.actionBusy || !a.canMutateGitWorkspace() ||
		a.professionalBranchCheckedOutElsewhere(branch.Name) {
		return
	}
	a.checkoutBranch(branch.Name)
}
