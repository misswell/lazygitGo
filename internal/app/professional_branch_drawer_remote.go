package app

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalRemoteBranchRow struct {
	ref    string
	folder bool
	closed bool
	count  int
}

func professionalRemoteFolderKey(prefix string) string { return "\x00professional-remote/" + prefix }

func (a *app) toggleProfessionalRemoteFolder(item professionalRemoteBranchRow) {
	if a.branchTools.closed == nil {
		a.branchTools.closed = map[string]bool{}
	}
	a.branchTools.closed[professionalRemoteFolderKey(item.ref)] = !item.closed
	a.branchRowsVersion++
}

// Remote rows carry the original ref, including the remote name. A folder is
// never passed to a branch action.
func (a *app) professionalRemoteBranchRows() []professionalRemoteBranchRow {
	return a.branchLists().professionalRemoteRows
}

func (a *app) buildProfessionalRemoteBranchRows(entries []remoteBranchEntry) []professionalRemoteBranchRow {
	refs := make([]string, 0, len(entries))
	for _, entry := range entries {
		refs = append(refs, entry.ref())
	}
	rows := make([]professionalRemoteBranchRow, 0, len(refs))
	if strings.TrimSpace(a.branchSearch) != "" || a.branchListFilterApplied.active() {
		for _, ref := range refs {
			rows = append(rows, professionalRemoteBranchRow{ref: ref})
		}
		return rows
	}
	var appendLevel func([]string, string)
	appendLevel = func(refs []string, parent string) {
		groups := map[string][]string{}
		for _, ref := range refs {
			if part, _, ok := strings.Cut(strings.TrimPrefix(ref, parent), "/"); ok {
				groups[parent+part] = append(groups[parent+part], ref)
			}
		}
		placed := map[string]bool{}
		for _, ref := range refs {
			part, _, folder := strings.Cut(strings.TrimPrefix(ref, parent), "/")
			if !folder {
				rows = append(rows, professionalRemoteBranchRow{ref: ref})
				continue
			}
			prefix := parent + part
			if placed[prefix] {
				continue
			}
			placed[prefix] = true
			closed := a.branchTools.closed[professionalRemoteFolderKey(prefix)]
			rows = append(rows, professionalRemoteBranchRow{ref: prefix, folder: true, closed: closed, count: len(groups[prefix])})
			if !closed {
				appendLevel(groups[prefix], prefix+"/")
			}
		}
	}
	appendLevel(refs, "")
	return rows
}

func (a *app) professionalRemoteBranchEntry(ref string) (remoteBranchEntry, int, bool) {
	for _, entry := range a.branchLists().remotes {
		if entry.ref() == ref {
			for index, item := range a.professionalRemoteBranchRows() {
				if !item.folder && item.ref == ref {
					return entry, index, true
				}
			}
			return remoteBranchEntry{}, -1, false
		}
	}
	return remoteBranchEntry{}, -1, false
}

func (a *app) professionalRemoteBranchGroup(folded bool) {
	ui.Column().Style(branchGroupStyle(folded)).Children(func() {
		a.branchGroupHeader(1, "Remote", func() int { return len(a.branchLists().remotes) }, folded)
		if folded {
			return
		}
		if len(a.branchLists().remotes) == 0 && a.showEmptyRemoteGroup() {
			a.emptyRemoteGroup()
			return
		}
		state := &a.branchRemoteList
		rows := func() []professionalRemoteBranchRow { return a.professionalRemoteBranchRows() }
		oldLabel := state.Label
		state.Label = func(index int) string {
			items := rows()
			if index < 0 || index >= len(items) {
				return ""
			}
			if items[index].folder {
				return items[index].ref + "/"
			}
			return items[index].ref
		}
		ui.OnCleanup(safeEvent0(func() { state.Label = oldLabel }))
		choose := func(item professionalRemoteBranchRow) {
			if item.folder {
				a.selectedBranch, a.selectedBranchRow = -1, -1
				a.selectedRemoteRef = ""
				return
			}
			if _, index, ok := a.professionalRemoteBranchEntry(item.ref); ok {
				a.selectBranchRemoteRow(index)
				a.resetBranchCommits()
				a.showRenameForm = false
			}
		}
		state.Chosen = func(index int) {
			items := rows()
			if index >= 0 && index < len(items) {
				choose(items[index])
			}
		}
		list := a.keyboardList(state, rows, func(item professionalRemoteBranchRow) string {
			if item.folder {
				return "folder:" + item.ref + ":" + strconv.FormatBool(item.closed) + ":" + strconv.Itoa(item.count)
			}
			return "branch:" + item.ref
		}, func(item professionalRemoteBranchRow, row ui.ListRow) {
			services := currentServices()
			label := item.ref
			if item.folder {
				label += "/"
			}
			element := ui.Row().Label(label).Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center),
				s.Padding(3, float32(6+12*strings.Count(item.ref, "/"))))
			element.Children(func() {
				if item.folder {
					arrow := chevronDownIcon
					if item.closed {
						arrow = chevronRightIcon
					}
					ui.Icon(arrow).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				} else {
					a.branchSelectionCheckbox(func() bool { return a.remoteBranchSelection[item.ref] }, func() { a.toggleRemoteBranchForBatch(item.ref) })
					ui.Icon(remotesIcon).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}
				name := item.ref
				if strings.TrimSpace(a.branchSearch) == "" && !a.branchListFilterApplied.active() {
					name = name[strings.LastIndex(name, "/")+1:]
				}
				ui.Text(name).Style(s.Grow(1), s.SingleLine(true)).Tooltip(item.ref)
				if item.folder {
					ui.Text(strconv.Itoa(item.count)).Style(s.TextColor(s.Palette.TextMuted))
				}
			})
			element.OnClick(handler(func() {
				state.chooseRow(row.Index())
				state.Focus()
				if item.folder {
					a.toggleProfessionalRemoteFolder(item)
				} else if a.branchSelectionMode {
					a.toggleRemoteBranchForBatch(item.ref)
				}
			}))
			if !item.folder {
				tintChecked(row, func() bool { return a.branchSelectionMode && a.remoteBranchSelection[item.ref] })
				element.ObserveInput(a.rightClickChooses(handler(func() { state.chooseRow(row.Index()) })))
				row.Element().PopoverMenu(safeEvent(func(menu *ui.Menu) {
					if entry, _, ok := a.professionalRemoteBranchEntry(item.ref); ok {
						a.remoteBranchMenu(menu, entry, services)
					}
					redraw()
				}))
			}
		})
		list.Element.Label(tr("Remote branches")).Style(s.Grow(1), s.MinHeight(0))
		list.Element.OnKey(safeEventBool(func(key ui.KeyEvent) bool {
			if key.Mods != 0 || key.Key != ui.KeyEnter || a.settings.DisableShortcuts {
				return false
			}
			items := rows()
			if a.branchRemoteSel < 0 || a.branchRemoteSel >= len(items) {
				return true
			}
			item := items[a.branchRemoteSel]
			handler(func() {
				if item.folder {
					a.toggleProfessionalRemoteFolder(item)
				} else {
					choose(item)
				}
			})()
			return true
		}))
	})
}
