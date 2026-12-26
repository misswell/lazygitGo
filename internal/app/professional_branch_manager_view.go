package app

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) professionalBranchManagerModal() {
	closePanel := func() { a.branchManager = nil }
	a.actionDialog(func() bool { return a.branchManager != nil }, 1140, "Manage branches", closePanel, func(panel, _ ui.Element) {
		m := a.branchManager
		panel.Style(s.Height(630), s.MinWidth(0), s.Gap(10), s.Padding(16))
		a.dialogHeader(branchIcon, tr("Manage branches"), func() string {
			return trf("Active branches have a commit in the last %d days.", branchStaleDays)
		}, "Close branch manager", closePanel)
		type revision struct {
			seq, generation uint64
			loading         bool
		}
		ui.Watch(live(func() revision { return revision{a.snapshotSeq, a.generation, a.branchTipsLoading} }), func(now, previous revision) {
			if a.branchManager != m {
				return
			}
			if m.root != a.snapshot.Root || m.generation != now.generation {
				closePanel()
				redraw()
				return
			}
			if m.snapshot != now.seq {
				m.snapshot = now.seq
				clear(m.checked)
				redraw()
			}
			if !now.loading && (now.seq != previous.seq || previous.loading && a.branchTipsError == "") {
				a.requestBranchTips(false)
			}
		})
		type listKey struct {
			seq, tips         uint64
			version, activity int
			remote            bool
			query             string
		}
		key := ui.NewMemo(live(func() listKey {
			return listKey{a.snapshotSeq, a.branchTipsSeq, a.branchRowsVersion, m.activity, m.remote, m.query}
		}))
		list := ui.NewMemo(func() *managedBranchList {
			key.Get()
			return m.list(a)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
			for _, remote := range []bool{false, true} {
				label := "Local branches"
				if remote {
					label = "Remote branches"
				}
				active := liveBool(func() bool { return m.remote == remote })
				compactTextButton(navButton(tr(label))).Checked(active).Style(selectedButtonLook(active)).
					OnClick(handler(func() {
						if m.remote != remote {
							m.remote = remote
							clear(m.checked)
						}
					}))
			}
			ui.Spacer()
			field := searchField(bind(&m.query)).Placeholder(tr("Search branches"))
			recordedField(field.Element).Label(tr("Search branches")).AutoFocus().Style(s.Width(280), s.MinWidth(120), s.Shrink(1))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			for index, label := range []string{"All", "Active", "Inactive"} {
				text := func() string { return fmt.Sprintf("%s (%d)", tr(label), list.Get().counts[index]) }
				active := liveBool(func() bool { return m.activity == index })
				button := compactTextButton(navButton("")).Label(text).Checked(active).Style(selectedButtonLook(active))
				button.Children(func() { ui.Text(text).Style(s.SingleLine(true)) })
				button.OnClick(handler(func() { m.activity = index }))
			}
			ui.Text(live(func() string {
				if a.branchTipsLoading {
					return tr("Loading branch tips…")
				}
				if n := list.Get().unknown; n > 0 {
					return trf("Unknown date (%d)", n)
				}
				return ""
			})).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0)).
				Tooltip(live(func() string { return a.branchTipsError }))
		})
		columns := []ui.TableColumn{
			{ID: "select", Width: 40, Fixed: true, Align: s.Center},
			{ID: "branch", Title: tr("Branch"), Width: 204},
			{ID: "tracking", Title: tr("Tracking"), Width: 168},
			{ID: "subject", Title: tr("Latest commit"), MinWidth: 180},
			{ID: "time", Title: tr("Time"), Width: 154},
			{ID: "author", Title: tr("Author"), Width: 132},
			{ID: "actions", Title: tr("Actions"), Width: 86, Align: s.Center},
		}
		ui.Table(func() []managedBranch { return list.Get().rows }, func(row managedBranch) managedBranch { return row },
			columns, func(row managedBranch, col int) { m.cell(a, row, col) }).
			RowHeight(34).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		ui.Show(func() bool { return len(list.Get().rows) == 0 }, func() { mutedNote(tr("No branches")) })
		ui.Divider()
		selection := ui.NewMemo(live(func() [2]int {
			var counts [2]int
			for _, row := range list.Get().rows {
				if !row.protected {
					counts[0]++
					if m.checked[row.ref] {
						counts[1]++
					}
				}
			}
			return counts
		}))
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
			all := bindFunc(func() bool {
				counts := selection.Get()
				return counts[0] > 0 && counts[0] == counts[1]
			}, func(value bool) {
				for _, row := range m.list(a).rows {
					if !row.protected {
						m.checked[row.ref] = value
					}
				}
			})
			recordedInput(ui.Checkbox(all, tr("Select all"))).Disabled(liveBool(func() bool {
				return !m.valid(a) || selection.Get()[0] == 0
			}))
			ui.Text(func() string { return trf("%d selected", selection.Get()[1]) })
			ui.Spacer()
			ui.DynamicOn(live(func() bool { return m.remote }), func(remote bool) {
				label := "Delete branches"
				if remote {
					label = "Delete remote branches"
				}
				navButton(tr(label)).Disabled(liveBool(func() bool { return !m.valid(a) || selection.Get()[1] == 0 })).
					OnClick(handler(func() { m.deleteChecked(a) }))
			})
		})
	})
}

func (m *professionalBranchManager) cell(a *app, row managedBranch, col int) {
	text := func(value string) {
		if value == "" {
			value = "—"
		}
		ui.Text(value).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1)).Tooltip(value)
	}
	switch col {
	case 0:
		checked := bindFunc(func() bool { return !row.protected && m.checked[row.ref] }, func(value bool) {
			if !row.protected && m.remote == row.remote && m.valid(a) {
				m.checked[row.ref] = value
			}
		})
		recordedInput(ui.Checkbox(checked, "")).Label(trf("Select branch %s", row.ref)).
			Disabled(liveBool(func() bool { return row.protected || !m.valid(a) }))
	case 1:
		if row.current {
			ui.Icon(menuCheckIcon).Label(tr("Current branch")).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
		}
		text(row.ref)
	case 2:
		text(row.tracking)
	case 3:
		text(row.subject)
	case 4:
		when := ""
		if row.unix > 0 {
			when = time.Unix(row.unix, 0).Format("2006-01-02 15:04")
		}
		text(when)
	case 5:
		text(row.author)
	case 6:
		button := quietButton(4).Label(trf("Branch actions for %s", row.ref)).Tooltip(tr("Actions"))
		button.Children(func() { ui.Icon(moreIcon).Style(s.FontSize(14)) })
		button.PopoverMenuButton(safeEvent(func(menu *ui.Menu) { m.rowMenu(a, row, menu) }))
		keepStopArrows(button)
	}
}

func (m *professionalBranchManager) rowMenu(a *app, row managedBranch, menu *ui.Menu) {
	action := func(label string, blocked bool, run func(managedBranch)) {
		menu.Item(tr(label)).Disabled(blocked || !m.valid(a)).OnClick(handler(func() {
			if blocked || !m.valid(a) || m.remote != row.remote {
				return
			}
			for _, current := range m.list(a).rows {
				if current.ref == row.ref && current.protected == row.protected && current.current == row.current {
					a.branchManager = nil
					run(current)
					return
				}
			}
		}))
	}
	action("Open in graph", false, func(r managedBranch) { a.openBranchInGraph(r.ref) })
	action("Compare with current branch", row.current, func(r managedBranch) { a.compareBranchWithCurrent(r.ref) })
	menu.Separator()
	if row.remote {
		action("Checkout detached", false, func(r managedBranch) {
			entry := r.entry(a)
			a.confirmCheckoutRemoteBranch(entry.remote, entry.branch)
		})
		action("Merge into current", false, func(r managedBranch) {
			entry := r.entry(a)
			a.confirmMergeBranch(remoteLocalBranch(entry.remote, entry.branch))
		})
		action("Delete remote branch", row.protected, func(r managedBranch) {
			entry := r.entry(a)
			a.confirmDeleteRemoteBranch(entry.remote, entry.branch)
		})
		return
	}
	action("Checkout", row.protected, func(r managedBranch) { a.checkoutBranch(r.ref) })
	action("Merge into current", row.current, func(r managedBranch) { a.confirmMergeBranch(a.snapshot.Branches[r.source]) })
	action("Delete branch", row.protected, func(r managedBranch) { a.confirmDeleteBranch(a.snapshot.Branches[r.source]) })
}
