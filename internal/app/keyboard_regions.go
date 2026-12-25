package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Keyboard regions. A region is a pane (keyboardPane: a list, a diff, an
// editor, an Overview card) or a row of buttons (a toolbar, a panel's header,
// a diff's options row). Inside a region the arrows do what the region is
// for: a list moves its selection, a row walks its buttons, an editor its
// caret. At a region's edge the arrow goes on to the region next that way,
// which one rule finds on every page (regionTarget), and lands where the
// focus last was in that region (regionEnter). Tab and Shift+Tab go from
// region to region in reading order (cycleKeyboardStops).

// frameRegions are panes that only frame rows of buttons of their own, with
// nothing to focus themselves: their rows are the regions.
var frameRegions = map[string]bool{"toolbar": true, "status": true}

// regionRects are the regions the arrows move between, keyed as the panes and
// rows are: the panes and the rows of buttons (layoutKeys).
func (a *app) regionRects() map[string]ui.Rect {
	all := make(map[string]ui.Rect, len(a.keyboardRects)+len(a.buttonRows))
	keep := func(id string) bool {
		switch {
		case frameRegions[id]:
			return a.professionalKeyboardFramePane(id)
		case a.diffFullscreen:
			return strings.HasPrefix(id, "fullscreen-")
		case a.branchFullscreen:
			return strings.HasPrefix(id, "branch-")
		}
		return true
	}
	for id, r := range a.keyboardRects {
		if keep(id) && r.W > 0 && r.H > 0 {
			all[id] = r
		}
	}
	for i, r := range a.buttonRows {
		if r.rect.W > 0 && r.rect.H > 0 {
			all[rowKey(i)] = r.rect
		}
	}
	return all
}

// regionTarget is the region an arrow leads to from region from, going dx or
// dy: the nearest one straight that way, whose span across overlaps from's;
// with none straight on, the nearest one that way, by how far on and across
// together, of those that lie more that way than across. A panel with nothing in it is a region too
// (emptyRegion), so straight on never crosses an empty panel.
// A region around from, or inside it, lies no way from it, except that Down
// goes into a region that holds others, onto the first of them.
func (a *app) regionTarget(from string, dx, dy float32) string {
	rects := a.regionRects()
	target := regionTargetIn(rects, from, dx, dy)
	if dx == 0 {
		// Search fields and action buttons can share one toolbar line. Up
		// from the field goes to those actions, and Up from the content still
		// lands on the actions rather than stopping on the field nearest the
		// column's centre.
		if dy < 0 {
			if row, ok := parseRowKey(from); ok && a.rowKind(row) == kindField {
				if buttonRow := a.buttonRowSharingLine(row, kindButton); buttonRow != "" &&
					!buttonRowInsideLeavingPane(rects, from, buttonRow, target) {
					target = buttonRow
				}
			} else if row, ok := parseRowKey(target); ok && a.rowKind(row) == kindField {
				if buttonRow := a.buttonRowBesideField(rects, from, row); buttonRow != "" {
					target = buttonRow
				}
			}
			// A button row can sit between the button it left and the next
			// row the general spatial search chose. Climb the nearer row in
			// reading order, as the page's stacked button rows require.
			if row, ok := parseRowKey(from); ok && a.rowKind(row) == kindButton {
				if between := a.buttonRowAboveInReadingOrder(rects, from, target); between != "" {
					target = between
				}
			}
		}
		// Down from buttons sharing a field's visual line returns to that
		// line before leaving the toolbar for the content below it.
		if dy > 0 {
			if row, ok := parseRowKey(from); ok && a.rowKind(row) == kindButton {
				if fieldRow := a.buttonRowSharingLine(row, kindField); fieldRow != "" {
					// A button drawn inside a field is not a sibling sharing
					// its toolbar line, so Down leaves the field instead of
					// cycling back into it.
					if field, ok := rects[fieldRow]; !ok || !contains(field, rects[from]) {
						target = fieldRow
					}
				}
			}
		}
	}
	// A button row may end beside the tab strip of the panel it opens. The
	// strip is a better landing place than the panel body behind it, so it
	// keeps the first Tab stop in that direction even when the body overlaps
	// the same vertical band.
	if dx > 0 {
		if row, ok := parseRowKey(from); ok && row < len(a.buttonRows) &&
			a.rowKind(row) == kindButton {
			tabs := map[string]ui.Rect{}
			if cur, ok := rects[from]; ok {
				tabs[from] = cur
			}
			for id, r := range rects {
				if n, ok := parseRowKey(id); ok && n < len(a.buttonRows) &&
					a.rowKind(n) == kindTab {
					tabs[id] = r
				}
			}
			if tab := regionTargetIn(tabs, from, dx, dy); tab != "" {
				target = tab
			}
		}
	}
	if target != "" || dy >= 0 {
		return target
	}
	return a.toolbarAbove(rects, from)
}

// buttonRowBesideField finds the action row sharing a field's visual line. A
// toolbar with a search box and a right-aligned action cluster can be one
// vertical stop for the arrows, while their different key behaviour still
// keeps them in separate horizontal rows.
func (a *app) buttonRowBesideField(rects map[string]ui.Rect, from string, fieldRow int) string {
	cur, ok := rects[from]
	if !ok || fieldRow < 0 || fieldRow >= len(a.buttonRows) {
		return ""
	}
	field := a.buttonRows[fieldRow].rect
	best, bestDist := "", float32(math.MaxFloat32)
	for id, r := range rects {
		row, ok := parseRowKey(id)
		if !ok || row >= len(a.buttonRows) || a.rowKind(row) != kindButton {
			continue
		}
		if r.X >= cur.X+cur.W || r.X+r.W <= cur.X {
			continue
		}
		if regionGap(cur, r, 0, -1) < -1 {
			continue
		}
		overlap := min(r.Y+r.H, field.Y+field.H) - max(r.Y, field.Y)
		if overlap <= min(r.H, field.H)/2 {
			continue
		}
		dist := abs32(r.X + r.W/2 - (cur.X + cur.W/2))
		if dist < bestDist || dist == bestDist && id < best {
			best, bestDist = id, dist
		}
	}
	return best
}

// buttonRowSharingLine finds the nearest row of want on the same visual line
// and in the same keyboard group as row n. Toolbars that put a search field
// and its actions on one line are still two vertical stops for the arrows.
func (a *app) buttonRowSharingLine(n int, want buttonKind) string {
	if n < 0 || n >= len(a.buttonRows) {
		return ""
	}
	span := a.buttonRows[n]
	if span.first < 0 || span.first >= len(a.buttons) {
		return ""
	}
	parent, cur := a.buttons[span.first].parent, a.buttonRowVisualRect(span)
	best, bestGap := -1, float32(math.MaxFloat32)
	for j, other := range a.buttonRows {
		if j == n || a.rowKind(j) != want || other.first < 0 || other.first >= len(a.buttons) ||
			a.buttons[other.first].parent != parent {
			continue
		}
		next := a.buttonRowVisualRect(other)
		overlap := min(cur.Y+cur.H, next.Y+next.H) - max(cur.Y, next.Y)
		if overlap <= min(cur.H, next.H)/2 {
			continue
		}
		gap := max(next.X-(cur.X+cur.W), cur.X-(next.X+next.W), float32(0))
		if gap > iconButtonWidth {
			continue
		}
		if gap < bestGap || gap == bestGap && (best < 0 || j < best) {
			best, bestGap = j, gap
		}
	}
	if best < 0 {
		return ""
	}
	return rowKey(best)
}

// buttonRowInsideLeavingPane reports whether from and candidate share a pane
// that target lies outside of. Filters and actions on a card's title row share
// a line, but Up from them should leave the card rather than step sideways to
// its sibling row.
func buttonRowInsideLeavingPane(rects map[string]ui.Rect, from, candidate, target string) bool {
	targetRect, ok := rects[target]
	if !ok {
		return false
	}
	fromRect, ok := rects[from]
	if !ok {
		return false
	}
	candidateRect, ok := rects[candidate]
	if !ok {
		return false
	}
	for id, pane := range rects {
		if _, row := parseRowKey(id); row {
			continue
		}
		if contains(pane, fromRect) && contains(pane, candidateRect) && !contains(pane, targetRect) {
			return true
		}
	}
	return false
}

// buttonRowVisualRect is the place a recorded row's buttons occupy, without
// the larger area a lone list stop can stand for.
func (a *app) buttonRowVisualRect(span buttonRow) ui.Rect {
	r := a.rowButtonRect(span.first)
	for i := span.first + 1; i <= span.last; i++ {
		if next := a.rowButtonRect(i); next.W > 0 && next.H > 0 {
			r = unionRect(r, next)
		}
	}
	return r
}

// buttonRowAboveInReadingOrder finds the button row above from that continues
// its reading order before the target the spatial search chose. A button-row
// target keeps the closer-row rule. A tab target gives way to the closest
// button row above in the same column and owning group. A frame stays the
// target so its controls are not split into separate regions.
func (a *app) buttonRowAboveInReadingOrder(rects map[string]ui.Rect, from, target string) string {
	fromRow, ok := parseRowKey(from)
	if !ok || fromRow < 0 || fromRow >= len(a.buttonRows) ||
		a.rowKind(fromRow) != kindButton {
		return ""
	}
	cur, curOK := rects[from]
	if !curOK {
		return ""
	}
	targetRow, targetIsRow := parseRowKey(target)
	if !targetIsRow || targetRow < 0 || targetRow >= len(a.buttonRows) {
		return ""
	}
	direct, directOK := rects[target]
	if !directOK {
		return ""
	}
	targetKind := a.rowKind(targetRow)
	if targetKind != kindButton {
		if targetKind != kindTab {
			return ""
		}
		return a.buttonRowAboveForTabTarget(rects, fromRow, cur)
	}
	if targetRow == fromRow {
		return ""
	}
	directGap := regionGap(cur, direct, 0, -1)
	if directGap < -1 {
		return ""
	}
	sourceCenter := cur.X + cur.W/2
	directAcross := float32(math.MaxFloat32)
	if directButton := a.rowButtonRect(a.rowButtonNearest(targetRow, sourceCenter)); directButton.W > 0 {
		directAcross = abs32(directButton.X + directButton.W/2 - sourceCenter)
	}
	best, bestGap, bestAcross := "", float32(math.MaxFloat32), float32(math.MaxFloat32)
	for n, span := range a.buttonRows {
		if n == fromRow || n == targetRow || a.rowKind(n) != kindButton {
			continue
		}
		above := a.buttonRowVisualRect(span)
		if above.W <= 0 || above.H <= 0 {
			continue
		}
		gap := regionGap(cur, above, 0, -1)
		if gap < -1 || gap >= directGap-4 {
			continue
		}
		candidate := a.rowButtonRect(a.rowButtonNearest(n, sourceCenter))
		if candidate.W <= 0 || candidate.H <= 0 {
			continue
		}
		across := abs32(candidate.X + candidate.W/2 - sourceCenter)
		if across > directAcross {
			continue
		}
		id := rowKey(n)
		if gap < bestGap || gap == bestGap &&
			(across < bestAcross || across == bestAcross && (best == "" || id < best)) {
			best, bestGap, bestAcross = id, gap, across
		}
	}
	return best
}

// buttonRowAboveForTabTarget keeps Up inside a panel when the spatial search
// chose a tab on the far side. The candidate must be a real button row in the
// same owning group, above from, and within the column of the pane beneath it.
func (a *app) buttonRowAboveForTabTarget(rects map[string]ui.Rect, fromRow int, cur ui.Rect) string {
	fromParent, ok := a.buttonRowParent(fromRow)
	if !ok {
		return ""
	}
	column, hasColumn := buttonRowColumnBelow(rects, cur)
	best, bestGap, bestAcross := "", float32(math.MaxFloat32), float32(math.MaxFloat32)
	for n, span := range a.buttonRows {
		if n == fromRow || a.rowKind(n) != kindButton {
			continue
		}
		parent, ok := a.buttonRowParent(n)
		if !ok || parent != fromParent {
			continue
		}
		above := a.buttonRowVisualRect(span)
		if above.W <= 0 || above.H <= 0 || hasColumn && rectHorizontalOverlap(column, above) <= 0 {
			continue
		}
		gap := regionGap(cur, above, 0, -1)
		if gap < -1 {
			continue
		}
		across := rectHorizontalGap(cur, above)
		id := rowKey(n)
		if gap < bestGap || gap == bestGap &&
			(across < bestAcross || across == bestAcross && (best == "" || id < best)) {
			best, bestGap, bestAcross = id, gap, across
		}
	}
	return best
}

func (a *app) buttonRowParent(n int) (int, bool) {
	if n < 0 || n >= len(a.buttonRows) {
		return 0, false
	}
	span := a.buttonRows[n]
	if span.first < 0 || span.first >= len(a.buttons) {
		return 0, false
	}
	return a.buttons[span.first].parent, true
}

// buttonRowColumnBelow finds the pane directly below a row's column. Its
// horizontal span keeps rows from the other side of a split out of the climb.
func buttonRowColumnBelow(rects map[string]ui.Rect, cur ui.Rect) (ui.Rect, bool) {
	best, bestOverlap, bestID := ui.Rect{}, float32(0), ""
	for id, r := range rects {
		if _, isRow := parseRowKey(id); isRow || frameRegions[id] || r.W <= 0 || r.H <= 0 || r.Y < cur.Y {
			continue
		}
		overlap := rectHorizontalOverlap(cur, r)
		if overlap <= 0 {
			continue
		}
		if overlap > bestOverlap || overlap == bestOverlap &&
			(bestID == "" || r.Y < best.Y || r.Y == best.Y && id < bestID) {
			best, bestOverlap, bestID = r, overlap, id
		}
	}
	return best, bestOverlap > 0
}

func rectHorizontalOverlap(a, b ui.Rect) float32 {
	return min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
}

func rectHorizontalGap(a, b ui.Rect) float32 {
	return max(b.X-(a.X+a.W), a.X-(b.X+b.W), float32(0))
}

// toolbarAbove is where Up goes with nothing above straight on: the window's
// toolbar along the page's top, wherever along it, as the repository's
// buttons at the window's far end above a sidebar. Its row nearest across
// wins. From the toolbar itself, nothing: Up goes on to the tab strip.
func (a *app) toolbarAbove(rects map[string]ui.Rect, from string) string {
	bar := a.keyboardRects["toolbar"]
	cur, ok := rects[from]
	if bar.W <= 0 || !ok || contains(bar, cur) {
		return ""
	}
	best, bestAcross := "", float32(math.MaxFloat32)
	for id, r := range rects {
		if !strings.HasPrefix(id, "row:") || !contains(bar, r) || regionGap(cur, r, 0, -1) < -1 {
			continue
		}
		across := float32(math.Abs(float64(r.X + r.W/2 - (cur.X + cur.W/2))))
		if across < bestAcross || across == bestAcross && id < best {
			best, bestAcross = id, across
		}
	}
	return best
}

func regionTargetIn(rects map[string]ui.Rect, from string, dx, dy float32) string {
	cur, ok := rects[from]
	if !ok {
		return ""
	}
	if dy > 0 {
		// Down goes into a region that holds others, as an Overview card
		// holds its filters: onto the first of them, in reading order.
		// Down from the last goes on past the region.
		inner := ""
		for id, r := range rects {
			if id != from && contains(cur, r) && (inner == "" || readsBefore(r, rects[inner])) {
				inner = id
			}
		}
		if inner != "" {
			return inner
		}
	}
	type candidate struct {
		id          string
		gap, across float32
	}
	better := func(c, than candidate) bool {
		switch {
		case than.id == "":
			return true
		case c.gap < than.gap-4:
			return true
		case c.gap > than.gap+4:
			return false
		case c.across != than.across:
			return c.across < than.across
		}
		return c.id < than.id
	}
	var straight, nearest candidate
	for id, r := range rects {
		if id == from {
			continue
		}
		gap := regionGap(cur, r, dx, dy)
		if gap < -1 {
			continue
		}
		var overlap bool
		var across float32
		if dy != 0 {
			overlap = r.X < cur.X+cur.W && cur.X < r.X+r.W
			across = (r.X + r.W/2) - (cur.X + cur.W/2)
		} else {
			overlap = r.Y < cur.Y+cur.H && cur.Y < r.Y+r.H
			across = (r.Y + r.H/2) - (cur.Y + cur.H/2)
		}
		c := candidate{id, max(gap, 0), float32(math.Abs(float64(across)))}
		if overlap && better(c, straight) {
			straight = c
		}
		// Off to the side, a region counts only while it lies more that way
		// than across: Up from a column's top does not jump across the page
		// to the far side's header. How far across counts as much as how
		// far on.
		if !overlap && c.gap < c.across/2 {
			continue
		}
		if nearest.id == "" || c.gap+c.across < nearest.gap+nearest.across ||
			c.gap+c.across == nearest.gap+nearest.across && c.id < nearest.id {
			nearest = c
		}
	}
	if straight.id == "" {
		return nearest.id
	}
	return straight.id
}

// contains reports whether inner lies wholly within outer.
func contains(outer, inner ui.Rect) bool {
	return inner.X >= outer.X-1 && inner.Y >= outer.Y-1 &&
		inner.X+inner.W <= outer.X+outer.W+1 && inner.Y+inner.H <= outer.Y+outer.H+1
}

// readsBefore reports whether a comes before b in reading order: the higher
// line first, then the one further left.
func readsBefore(a, b ui.Rect) bool {
	if a.Y+a.H/2 < b.Y || b.Y+b.H/2 < a.Y {
		return a.Y < b.Y
	}
	return a.X < b.X
}

// regionGap is the room between from's edge and to's facing edge, going dx or
// dy; below zero when they overlap that way.
func regionGap(from, to ui.Rect, dx, dy float32) float32 {
	switch {
	case dx > 0:
		return to.X - (from.X + from.W)
	case dx < 0:
		return from.X - (to.X + to.W)
	case dy > 0:
		return to.Y - (from.Y + from.H)
	}
	return from.Y - (to.Y + to.H)
}

// canRegionMove reports whether an arrow leads anywhere out of region from:
// to another region, or up past the page's top to the window's tab strip.
func (a *app) canRegionMove(from string, dx, dy float32) bool {
	return a.regionTarget(from, dx, dy) != "" || dy < 0 && a.focusChromeAbove != nil
}

// regionMove moves the focus out of region from, going dx or dy. button is the
// button the focus leaves, or -1 from a pane. It reports whether it moved.
func (a *app) regionMove(from string, dx, dy float32, button int) bool {
	rects := a.regionRects()
	at := rects[from]
	if r := a.rowButtonRect(button); r.W > 0 {
		at = r
	} else {
		// From a pane, the row's button over the pane's start, where the
		// pane's own controls are.
		at = ui.Rect{X: at.X, Y: at.Y, H: at.H}
	}
	// A row whose buttons cannot take the focus is passed over.
	for range len(rects) {
		target := a.regionTarget(from, dx, dy)
		if target == "" {
			break
		}
		if a.regionEnter(target, at, dx, dy) {
			return true
		}
		from = target
	}
	if dy < 0 && a.focusChromeAbove != nil {
		// Above the page's top is the window's own tab strip.
		a.chromeReturnPane = ""
		if button < 0 {
			a.chromeReturnPane = from
		}
		a.focusChromeAbove(button)
		return true
	}
	return false
}

// regionEnter puts the focus in a region: a pane takes it itself; in a row it
// goes back to the button it last left there, or else to the button nearest
// to where it comes from (at), the first going right and the last going left.
func (a *app) regionEnter(target string, at ui.Rect, dx, dy float32) bool {
	n, ok := parseRowKey(target)
	if !ok {
		if a.professionalKeyboardFramePane(target) {
			// A professional header or status strip is one native focus group.
			// Its recorded controls can take focus directly. A frame with no
			// recorded control cannot take an arrow landing itself without
			// dropping focus, so leave the arrows on the button they had.
			return a.focusProfessionalKeyboardFrameAt(target, at)
		}
		a.keyboardGo("", target)
		return true
	}
	if n >= len(a.buttonRows) {
		return false
	}
	span := a.buttonRows[n]
	pick := -1
	if x, ok := a.regionMemory[a.rowMemoryKey(n)]; ok {
		pick = a.rowButtonNearest(n, x)
	} else {
		switch {
		case dy != 0:
			if dy < 0 {
				if a.buttonRowSharingLine(n, kindField) != "" {
					pick = a.rowButtonNearestRightCluster(n, at.X+at.W/2)
				} else {
					pick = a.rowButtonNearest(n, at.X+at.W/2)
				}
			} else {
				pick = a.rowButtonNearest(n, at.X+at.W/2)
			}
		case dx > 0:
			pick = span.first
		default:
			pick = span.last
		}
	}
	return a.focusButton(pick, 0) || a.focusRow(n)
}

// rowButtonNearest is the button of row n whose middle lies nearest to x.
func (a *app) rowButtonNearest(n int, x float32) int {
	span := a.buttonRows[n]
	best, bestDist := span.first, float32(math.MaxFloat32)
	for j := span.first; j <= span.last; j++ {
		r := a.rowButtonRect(j)
		if d := float32(math.Abs(float64(r.X + r.W/2 - x))); d < bestDist {
			best, bestDist = j, d
		}
	}
	return best
}

// rowButtonNearestRightCluster picks the rightmost visual cluster of a row
// when coming up from below. A header often pairs a left-aligned filter with a
// right-aligned action group; Up should reach the actions, as it did when
// those groups occupied separate lines. Left and Right still walk the whole
// recorded row.
func (a *app) rowButtonNearestRightCluster(n int, x float32) int {
	span := a.buttonRows[n]
	first := span.first
	for j := span.last; j > span.first; j-- {
		prev := a.rowButtonRect(j - 1)
		cur := a.rowButtonRect(j)
		if cur.X-(prev.X+prev.W) > iconButtonWidth {
			break
		}
		first = j - 1
	}
	best, bestDist := first, float32(math.MaxFloat32)
	for j := first; j <= span.last; j++ {
		r := a.rowButtonRect(j)
		if d := abs32(r.X + r.W/2 - x); d < bestDist {
			best, bestDist = j, d
		}
	}
	return best
}

// rowMemoryKey names row n for the region memory by where it sits, which
// holds from frame to frame where its index may not.
func (a *app) rowMemoryKey(n int) string {
	r := a.buttonRows[n].rect
	return fmt.Sprintf("%d,%d", int(r.Y/4), int(r.X/4))
}

// rememberRegionButton notes the button the focus is on, so the arrows and Tab
// coming back to its row land there again.
func (a *app) rememberRegionButton(i int) {
	row := a.rowIndexOf(i)
	if row < 0 {
		return
	}
	if a.regionMemory == nil {
		a.regionMemory = map[string]float32{}
	}
	r := a.rowButtonRect(i)
	a.regionMemory[a.rowMemoryKey(row)] = r.X + r.W/2
}

// rowEntryButton is the button Tab lands on in row n: the one last left there,
// or else the first going forward and the last going back.
func (a *app) rowEntryButton(n, delta int) int {
	if x, ok := a.regionMemory[a.rowMemoryKey(n)]; ok {
		return a.rowButtonNearest(n, x)
	}
	if delta < 0 {
		return a.buttonRows[n].last
	}
	return a.buttonRows[n].first
}

// drawRegionOverlay draws, while the keyboard-regions overlay is on, every
// region's outline and name, and from the region that has the focus an arrow
// to the region each arrow key leads to.
func (a *app) drawRegionOverlay(p *ui.Painter, _ ui.Rect) {
	rects := a.regionRects()
	pane := style.RGBA(242, 140, 51, 0.9)
	row := style.RGBA(77, 191, 242, 0.9)
	focus := style.RGBA(242, 77, 89, 1)
	text := func(x, y float32, label string, size float32, c style.Color) {
		p.Text(ui.ShapeText(label, style.FontSize(size), 0), x, y, c)
	}
	for id, r := range rects {
		c := pane
		if strings.HasPrefix(id, "row:") {
			c = row
		}
		width := float32(1)
		if id == a.regionFocused {
			c, width = focus, 2.5
		}
		p.Border(r, c, width, 3)
		text(r.X+3, r.Y+1, id, 9, c)
	}
	from, ok := rects[a.regionFocused]
	if !ok {
		return
	}
	cx, cy := from.X+from.W/2, from.Y+from.H/2
	for _, d := range regionArrows {
		to, ok := rects[a.regionTarget(a.regionFocused, d.dx, d.dy)]
		if !ok {
			continue
		}
		tx, ty := to.X+to.W/2, to.Y+to.H/2
		p.Line(cx, cy, tx, ty, 1.5, focus)
		p.Fill(ui.Rect{X: tx - 7, Y: ty - 7, W: 14, H: 14}, focus, 7)
		text(tx-4, ty-6, map[ui.Key]string{ui.KeyUp: "↑", ui.KeyDown: "↓", ui.KeyLeft: "←", ui.KeyRight: "→"}[d.key], 10, style.RGBA(255, 255, 255, 1))
	}
}

type regionArrow struct {
	key    ui.Key
	name   string
	dx, dy float32
}

// regionArrows are the four arrow keys and the way each goes.
var regionArrows = []regionArrow{{ui.KeyUp, "Up", 0, -1}, {ui.KeyDown, "Down", 0, 1}, {ui.KeyLeft, "Left", -1, 0}, {ui.KeyRight, "Right", 1, 0}}

// emptyRegion makes a panel that has nothing in it yet, as a details panel
// before anything is chosen, a region of its own: the arrows stop in it as
// in the panel it is, and go on from it to the regions around it, rather
// than passing over it to whatever lies beyond.
// label names it, as the text it shows.
func (a *app) emptyRegion(id, label string, e ui.Element) ui.Element {
	out := a.keyboardPane(id, e.Focusable().Label(label))
	for _, d := range regionArrows {
		a.onKeyShortcut(out, 0, d.key, shortcut("region/"+strings.ToLower(d.name), d.name, tr("Move between buttons and panels")),
			func() bool { a.layoutKeys(); return a.canRegionMove(id, d.dx, d.dy) },
			func() { a.regionMove(id, d.dx, d.dy, -1) })
	}
	return out
}

// focusedRegion is the region that has the focus: the row of the button that
// has it, the innermost, or else the pane. A row comes first: a card holds the
// focus within it while one of its own buttons has it.
func (a *app) focusedRegion() string {
	for i := len(a.buttons) - 1; i >= 0; i-- {
		if a.buttons[i].handle.FocusWithin() {
			if row := a.rowIndexOf(i); row >= 0 {
				return rowKey(row)
			}
		}
	}
	return a.focusedKeyboardPane()
}
