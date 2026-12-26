package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalHistoryAdvancedFilterOpensFromToolbarAndMenu(t *testing.T) {
	h := menuTestApp(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history", func() bool { return !h.app.historyFilter.loading })
	h.refresh()
	if err := h.tester.Click("Filter commits"); err != nil {
		t.Fatalf("open advanced filter from toolbar: %v", err)
	}
	h.refresh()
	if !h.app.filterOpen || h.app.filterTarget != sectionHistory {
		t.Fatal("toolbar did not open the History filter")
	}
	h.press(t, ui.KeyEscape)
	if h.app.filterOpen {
		t.Fatal("Escape did not close the History filter")
	}
	chooseHistoryMoreAction(t, h, "Filter commits")
	if !h.app.filterOpen || h.app.filterTarget != sectionHistory {
		t.Fatal("More did not open the History filter")
	}
}
