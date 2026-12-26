package app

import (
	"path"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalChangeOrder uint8

const (
	changeOrderDefault professionalChangeOrder = iota
	changeOrderPath
	changeOrderName
	changeOrderStatus
)

// Only reorder newly built rows, never the snapshot used for Git actions.
// The tree builder puts folders first, so adjacent files of the same depth
// form a sibling group. Headers and directory rows never move.
func (order professionalChangeOrder) sortRows(rows []changeRow) {
	if order == changeOrderDefault {
		return
	}
	compare := func(x, y changeRow) int {
		var by int
		switch order {
		case changeOrderName:
			by = strings.Compare(path.Base(x.file.Path), path.Base(y.file.Path))
		case changeOrderStatus:
			by = strings.Compare(changeStatusLetter(x), changeStatusLetter(y))
		}
		if by != 0 {
			return by
		}
		return strings.Compare(x.file.Path, y.file.Path)
	}
	for len(rows) > 0 {
		if !rows[0].isFile() {
			rows = rows[1:]
			continue
		}
		end := 1
		for end < len(rows) && rows[end].isFile() && rows[end].depth == rows[0].depth {
			end++
		}
		slices.SortFunc(rows[:end], compare)
		rows = rows[end:]
	}
}

func (a *app) professionalChangeSortButton() {
	active := liveBool(func() bool { return a.professionalPending.listOrder != changeOrderDefault })
	button := quietButton(5).Label(tr("Sort changed files")).Tooltip(tr("Sort changed files")).Checked(active)
	button.Style(selectedButtonLook(active))
	button.Children(func() { ui.Icon(sortAscendingIcon).Style(s.FontSize(14)) })
	button.PopoverMenuButton(safeEvent(a.professionalChangeSortMenu))
	keepStopArrows(button)
}

func (a *app) professionalChangeSortMenu(menu *ui.Menu) {
	for _, choice := range []struct {
		order professionalChangeOrder
		label string
	}{
		{changeOrderDefault, "Default order"},
		{changeOrderPath, "Path"},
		{changeOrderName, "File name"},
		{changeOrderStatus, "Status"},
	} {
		menu.Item(tr(choice.label)).Radio(a.professionalPending.listOrder == choice.order).OnClick(handler(func() {
			a.professionalPending.listOrder = choice.order
			a.syncChangesPane()
		}))
	}
}
