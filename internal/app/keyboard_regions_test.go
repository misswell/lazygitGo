package app

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// The one rule every arrow follows between regions.
func TestRegionTargetRule(t *testing.T) {
	rects := map[string]ui.Rect{
		"toolbar-row": {X: 900, Y: 10, W: 300, H: 30},  // at the window's end
		"header-row":  {X: 300, Y: 60, W: 280, H: 24},  // a panel's header
		"list":        {X: 300, Y: 90, W: 300, H: 600}, // under the header
		"details":     {X: 620, Y: 60, W: 600, H: 630}, // beside the list
		"status-row":  {X: 1000, Y: 760, W: 200, H: 24},
		"card":        {X: 300, Y: 800, W: 900, H: 200},
		"in-card-row": {X: 320, Y: 810, W: 200, H: 24}, // inside the card
	}
	for _, tc := range []struct {
		from   string
		dx, dy float32
		want   string
	}{
		// Straight up, the span across overlapping.
		{"list", 0, -1, "header-row"},
		// Straight down from the toolbar would be the details pane, which
		// overlaps; nearest straight on wins.
		{"toolbar-row", 0, 1, "details"},
		// The details pane leads down to the status bar's row.
		{"details", 0, 1, "status-row"},
		// Sideways: the region beside.
		{"list", 1, 0, "details"},
		{"details", -1, 0, "list"},
		// A region inside another lies no way from it: the card goes up to
		// the status row, not to its own header row...
		{"card", 0, -1, "status-row"},
		// ...but Down goes into it, onto the row it holds, and Up from that
		// row leaves the card for the list straight above.
		{"card", 0, 1, "in-card-row"},
		{"in-card-row", 0, -1, "list"},
		// Nothing above the toolbar's row.
		{"toolbar-row", 0, -1, ""},
	} {
		if got := regionTargetIn(rects, tc.from, tc.dx, tc.dy); got != tc.want {
			t.Errorf("from %s going (%v,%v): %q, want %q", tc.from, tc.dx, tc.dy, got, tc.want)
		}
	}
	// With nothing straight on, the nearest one that way by how far on and
	// across together, of those that lie more that way than across.
	side := map[string]ui.Rect{
		"column-top": {X: 120, Y: 277, W: 310, H: 48}, // the left column's top
		"header":     {X: 497, Y: 223, W: 656, H: 18}, // the far side's header, a little higher
		"toolbar":    {X: 1159, Y: 55, W: 221, H: 32}, // far up and far across
		"list":       {X: 190, Y: 200, W: 370, H: 640},
		"path-row":   {X: 104, Y: 870, W: 14, H: 14},
		"status-row": {X: 1306, Y: 864, W: 76, H: 26},
		"below-list": {X: 565, Y: 960, W: 40, H: 20},
	}
	for _, tc := range []struct {
		from   string
		dx, dy float32
		want   string
	}{
		// Up from a column's top does not jump across the page.
		{"column-top", 0, -1, ""},
		// Below and a little to the side: the nearest by on and across.
		{"list", 0, 1, "below-list"},
		// Along the status bar: the row at its other end, straight on.
		{"path-row", 1, 0, "status-row"},
	} {
		if got := regionTargetIn(side, tc.from, tc.dx, tc.dy); got != tc.want {
			t.Errorf("from %s going (%v,%v): %q, want %q", tc.from, tc.dx, tc.dy, got, tc.want)
		}
	}
}

func TestButtonRowAboveInReadingOrderWhenUpTargetIsNotAButtonRow(t *testing.T) {
	makeApp := func(rects []ui.Rect, kinds []buttonKind) *app {
		a := &app{rowButtonRects: append([]ui.Rect(nil), rects...)}
		for index, rect := range rects {
			a.buttons = append(a.buttons, buttonRec{kind: kinds[index]})
			a.buttonRows = append(a.buttonRows, buttonRow{
				first: index, last: index, rect: rect, seq: index + 1,
			})
		}
		return a
	}

	pageHeader := ui.Rect{X: 560, Y: 108, W: 72, H: 26}
	diffTab := ui.Rect{X: 760, Y: 104, W: 140, H: 35}
	sourceRow := ui.Rect{X: 40, Y: 320, W: 760, H: 32}
	a := makeApp([]ui.Rect{pageHeader, diffTab, sourceRow},
		[]buttonKind{kindButton, kindTab, kindButton})
	rects := map[string]ui.Rect{
		rowKey(0): pageHeader,
		rowKey(1): diffTab,
		rowKey(2): sourceRow,
	}
	if got := a.buttonRowAboveInReadingOrder(rects, rowKey(2), rowKey(1)); got != rowKey(0) {
		t.Fatalf("Up aimed at a diff tab stayed there instead of the header row: got %q", got)
	}

	headerButton := ui.Rect{X: 700, Y: 110, W: 64, H: 26}
	a = makeApp([]ui.Rect{headerButton, sourceRow},
		[]buttonKind{kindButton, kindButton})
	rects = map[string]ui.Rect{
		"toolbar": {X: 0, Y: 45, W: 1280, H: 56},
		rowKey(0): headerButton,
		rowKey(1): sourceRow,
	}
	if got := a.buttonRowAboveInReadingOrder(rects, rowKey(1), "toolbar"); got != "" {
		t.Fatalf("Up replaced the toolbar frame with a row inside or above it: got %q", got)
	}

	higherButton := ui.Rect{X: 480, Y: 210, W: 72, H: 26}
	directButton := ui.Rect{X: 500, Y: 230, W: 100, H: 26}
	a = makeApp([]ui.Rect{higherButton, directButton, sourceRow},
		[]buttonKind{kindButton, kindButton, kindButton})
	rects = map[string]ui.Rect{
		rowKey(0): higherButton,
		rowKey(1): directButton,
		rowKey(2): sourceRow,
	}
	if got := a.buttonRowAboveInReadingOrder(rects, rowKey(2), rowKey(1)); got != "" {
		t.Fatalf("Up replaced a straight button-row target with a farther row: got %q", got)
	}
}

func TestButtonRowAbovePrefersSamePanelButtonRowOverATab(t *testing.T) {
	makeApp := func(rects []ui.Rect, kinds []buttonKind, parents, seqs []int) *app {
		a := &app{rowButtonRects: append([]ui.Rect(nil), rects...)}
		for index, rect := range rects {
			a.buttons = append(a.buttons, buttonRec{
				kind: kinds[index], parent: parents[index], seq: seqs[index],
			})
			a.buttonRows = append(a.buttonRows, buttonRow{
				first: index, last: index, rect: rect, seq: seqs[index],
			})
		}
		return a
	}

	refresh := ui.Rect{X: 260, Y: 70, W: 96, H: 28}
	foreign := ui.Rect{X: 80, Y: 90, W: 80, H: 28}
	field := ui.Rect{X: 260, Y: 100, W: 120, H: 28}
	rightAction := ui.Rect{X: 460, Y: 84, W: 80, H: 28}
	collapse := ui.Rect{X: 40, Y: 280, W: 340, H: 32}
	diffTab := ui.Rect{X: 460, Y: 70, W: 150, H: 35}
	a := makeApp(
		[]ui.Rect{refresh, foreign, field, rightAction, collapse, diffTab},
		[]buttonKind{kindButton, kindButton, kindField, kindButton, kindButton, kindTab},
		[]int{7, 8, 7, 7, 7, 8},
		// The right row is closer to the tab, and the refresh row is built
		// after its source. Neither ordering nor vertical bands decide.
		[]int{100, 99, 98, 2, 3, 4},
	)
	rects := map[string]ui.Rect{
		"changes": {X: 40, Y: 320, W: 340, H: 400},
	}
	for index, rect := range []ui.Rect{refresh, foreign, field, rightAction, collapse, diffTab} {
		rects[rowKey(index)] = rect
	}
	if got := a.buttonRowAboveInReadingOrder(rects, rowKey(4), rowKey(5)); got != rowKey(0) {
		t.Fatalf("Up from the Changes title row did not prefer the refresh row in its own panel: got %q", got)
	}
}

func TestButtonRowAboveUsesCoordinatesInsteadOfBuildOrder(t *testing.T) {
	makeApp := func(rects []ui.Rect, seqs []int) *app {
		a := &app{rowButtonRects: append([]ui.Rect(nil), rects...)}
		for index, rect := range rects {
			a.buttons = append(a.buttons, buttonRec{
				kind: kindButton, parent: 7, seq: seqs[index],
			})
			a.buttonRows = append(a.buttonRows, buttonRow{
				first: index, last: index, rect: rect, seq: seqs[index],
			})
		}
		return a
	}

	nearer := ui.Rect{X: 200, Y: 180, W: 80, H: 26}
	direct := ui.Rect{X: 220, Y: 140, W: 100, H: 26}
	source := ui.Rect{X: 100, Y: 300, W: 300, H: 32}
	a := makeApp([]ui.Rect{nearer, direct, source}, []int{100, 50, 1})
	rects := map[string]ui.Rect{
		rowKey(0): nearer,
		rowKey(1): direct,
		rowKey(2): source,
	}
	if got := a.buttonRowAboveInReadingOrder(rects, rowKey(2), rowKey(1)); got != rowKey(0) {
		t.Fatalf("Up ignored the closer button row because its build order was later: got %q", got)
	}
}

func TestComputeButtonRowsSplitsFoldedRightAndLeftGroups(t *testing.T) {
	var buttons []buttonRec
	addRow := func(count int, rect ui.Rect, kind buttonKind, parent int, widths []float32) {
		x := rect.X
		for i := 0; i < count; i++ {
			w := rect.W / float32(count)
			if len(widths) > 0 {
				w = widths[i]
			}
			buttons = append(buttons, buttonRec{
				rect:   ui.Rect{X: x, Y: rect.Y, W: w, H: rect.H},
				kind:   kind,
				parent: parent,
				seq:    len(buttons) + 1,
			})
			x += w
		}
	}
	addRow(5, ui.Rect{X: 40, Y: 20, W: 300, H: 24}, kindButton, 1, nil)
	addRow(5, ui.Rect{X: 40, Y: 50, W: 300, H: 24}, kindButton, 2, nil)
	addRow(5, ui.Rect{X: 40, Y: 82, W: 360, H: 24}, kindButton, 3, nil) // Changes refresh row
	addRow(4, ui.Rect{X: 1100, Y: 40, W: 140, H: 26}, kindTab, 4, nil)  // Diff tab row
	addRow(2, ui.Rect{X: 900, Y: 300, W: 160, H: 24}, kindButton, 5, nil)
	addRow(3, ui.Rect{X: 900, Y: 330, W: 240, H: 24}, kindButton, 6, nil)
	addRow(3, ui.Rect{X: 900, Y: 360, W: 240, H: 24}, kindButton, 7, nil)
	// CI48 Linux geometry: the right Diff group and the lower left Changes
	// group overlap by a subpixel more than half a control's height.
	rightDiff := ui.Rect{X: 1103.5, Y: 105.5, W: 86, H: 26}
	leftChanges := ui.Rect{X: -0.5, Y: 118.35156, W: 786, H: 26.296875}
	addRow(3, rightDiff, kindButton, 0, []float32{28, 29, 29})
	addRow(4, leftChanges, kindButton, 0, []float32{196, 196, 197, 197})

	a := &app{buttons: buttons}
	a.computeButtonRows()
	if len(a.buttonRows) != 9 {
		t.Fatalf("button rows = %+v, want 9 rows with Diff and Changes separate", a.buttonRows)
	}
	if span := a.buttonRows[7]; span.first != 27 || span.last != 29 || span.rect != rightDiff {
		t.Fatalf("right Diff row = %+v, want span 27..29 rect %+v", span, rightDiff)
	}
	if span := a.buttonRows[8]; span.first != 30 || span.last != 33 || span.rect != leftChanges {
		t.Fatalf("left Changes row = %+v, want span 30..33 rect %+v", span, leftChanges)
	}
	if got := regionTargetIn(a.regionRects(), rowKey(8), 0, -1); got != rowKey(2) {
		t.Fatalf("raw Up from Changes row = %q, want refresh row %q", got, rowKey(2))
	}
	if got := a.regionTarget(rowKey(8), 0, -1); got != rowKey(2) {
		t.Fatalf("Up from Changes row = %q, want refresh row %q", got, rowKey(2))
	}
	if got := a.regionTarget(rowKey(7), 0, -1); got != rowKey(3) {
		t.Fatalf("Up from right Diff row = %q, want Diff tab row %q", got, rowKey(3))
	}

	t.Run("same-line different heights", func(t *testing.T) {
		a := &app{buttons: []buttonRec{
			{rect: ui.Rect{X: 40, Y: 20, W: 60, H: 24}, kind: kindButton, seq: 1},
			{rect: ui.Rect{X: 104, Y: 17, W: 60, H: 30}, kind: kindButton, seq: 2},
			{rect: ui.Rect{X: 168, Y: 21, W: 50, H: 22}, kind: kindButton, seq: 3},
		}}
		a.computeButtonRows()
		if len(a.buttonRows) != 1 || a.buttonRows[0].first != 0 || a.buttonRows[0].last != 2 {
			t.Fatalf("same-line buttons with different heights split into rows: %+v", a.buttonRows)
		}
	})

	t.Run("subpixel center shift", func(t *testing.T) {
		a := &app{buttons: []buttonRec{
			{rect: ui.Rect{X: 100, Y: 20, W: 60, H: 26}, kind: kindButton, seq: 1},
			{rect: ui.Rect{X: 0, Y: 20.3, W: 60, H: 26.2}, kind: kindButton, seq: 2},
		}}
		a.computeButtonRows()
		if len(a.buttonRows) != 1 || a.buttonRows[0].first != 0 || a.buttonRows[0].last != 1 {
			t.Fatalf("subpixel center shift split a same-line pair into rows: %+v", a.buttonRows)
		}
	})
}

// On every page, the arrow keys reach every region from the page's first
// pane: no region is an island only Tab or the pointer can get to.
func TestEveryRegionOfEveryPageIsReachableWithTheArrows(t *testing.T) {
	for _, section := range []int{sectionChanges, sectionHistory, sectionBranches, sectionStash, sectionTags, sectionOverview, sectionCode} {
		t.Run(workspaceSections[section], func(t *testing.T) {
			s, tt, _ := newShellTester(t, repository.Snapshot{Root: "/work/project"})
			tab := readyShellTab(s, "/work/project")
			s.activate(s.indexOf(tab))
			a := tab.app
			// A repository, not a plain folder, which has no sidebar.
			a.session = fakeSession{snapshot: a.snapshot}
			// Something on every page, so its panes are drawn as they are
			// in use.
			a.snapshot.Files = []repository.File{{Path: "docs/guide.md", Status: " M", Tracked: true, Unstaged: true}}
			a.snapshot.Branch = "main"
			a.snapshot.Commits = []repository.Commit{
				{Hash: "c2", ShortHash: "c2", Subject: "Second", Parents: []string{"c1"}},
				{Hash: "c1", ShortHash: "c1", Subject: "First"},
			}
			a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature"}}
			a.snapshot.Stashes = []repository.Stash{{Index: 0, Name: "WIP", Hash: "s0"}}
			a.snapshot.Tags = []repository.Tag{{Name: "v1.0.0"}}
			if section == sectionOverview {
				a.session = overviewShowcaseSession()
				a.prepareCockpit()
			}
			a.workspaceTab = section
			tt.Resize(1400, 900)
			for i := 0; i < 10; i++ {
				redraw()
				tt.Frame()
			}
			rects := a.regionRects()
			start := a.primaryKeyboardPane()
			if _, ok := rects[start]; !ok {
				start = "sidebar"
			}
			missed := unreachableRegions(a, start)
			if len(missed) > 0 {
				t.Errorf("from %s the arrows never reach: %s", start, strings.Join(missed, "; "))
			}
		})
	}
}

// unreachableRegions are the regions the four arrows never reach from start,
// each with where it sits. Use the complete runtime rule, including its
// fallback to the window toolbar above a page.
func unreachableRegions(a *app, start string) []string {
	rects := a.regionRects()
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, d := range [][2]float32{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			if to := a.regionTarget(from, d[0], d[1]); to != "" && !seen[to] {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}
	var missed []string
	for id, r := range rects {
		if !seen[id] {
			missed = append(missed, id+" "+rectString(r))
		}
	}
	sort.Strings(missed)
	return missed
}

func rectString(r ui.Rect) string {
	return fmt.Sprintf("(%.0f,%.0f %.0fx%.0f)", r.X, r.Y, r.W, r.H)
}

// Right from the workspace sidebar enters every page: its main pane, or on a
// page with none yet, as Compare refs before a comparison, its first field.
func TestSidebarRightEntersEveryPage(t *testing.T) {
	for _, section := range []int{sectionCompare, sectionChanges, sectionBranches, sectionOverview, sectionCode} {
		t.Run(workspaceSections[section], func(t *testing.T) {
			s, tt, _ := newShellTester(t, repository.Snapshot{Root: "/work/project"})
			tab := readyShellTab(s, "/work/project")
			s.activate(s.indexOf(tab))
			a := tab.app
			// A repository, not a plain folder, which has no sidebar.
			a.session = fakeSession{snapshot: a.snapshot}
			a.snapshot.Files = []repository.File{{Path: "docs/guide.md", Status: " M", Tracked: true, Unstaged: true}}
			a.snapshot.Branch = "main"
			a.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}}
			if section == sectionOverview {
				a.session = overviewShowcaseSession()
				a.prepareCockpit()
			}
			a.workspaceTab = section
			tt.Resize(1400, 900)
			frames := func() {
				for i := 0; i < 8; i++ {
					redraw()
					tt.Frame()
				}
			}
			frames()
			a.keyboardGo("", "sidebar")
			s.invalidate()
			frames()
			if a.regionFocused != "sidebar" {
				t.Fatalf("the keyboard could not focus the sidebar (focus in %q)", a.regionFocused)
			}
			tt.Key(0, ui.KeyRight)
			frames()
			region := a.regionFocused
			r, ok := a.regionRects()[region]
			sidebar := a.keyboardRects["sidebar"]
			if !ok || region == "sidebar" || r.X < sidebar.X+sidebar.W || r.Y > 800 {
				t.Fatalf("Right from the sidebar went to %q %v, not into the page", region, r)
			}
		})
	}
}
