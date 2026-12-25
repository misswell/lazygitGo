package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// utilityTabState marks a shell-owned tool page such as Table compare or
// Scheduled tasks. Its app intentionally stays in stateEmpty: the tab is not
// a repository, picker, restore target, or workbench replacement.
type utilityTabState struct {
	id            string
	title         string
	render        func(*app)
	renderVersion uint64
}

func (t *tab) isUtility() bool {
	return t != nil && t.app != nil && t.app.utilityTab != nil
}

func (t *tab) utilityTitle() string {
	if t == nil || t.app == nil || t.app.utilityTab == nil {
		return ""
	}
	if title := strings.TrimSpace(t.app.utilityTab.title); title != "" {
		return title
	}
	return tr("Tools")
}

// showUtilityTab shows the single shell tab for a stable tool ID. Reopening
// the same ID activates and updates that tab instead of adding another.
func (s *shell) showUtilityTab(id, title string, render func(*app)) {
	id = strings.TrimSpace(id)
	if id == "" || render == nil {
		return
	}
	title = strings.TrimSpace(title)
	for i, t := range s.tabs {
		if t == nil || !t.isUtility() || t.app.utilityTab.id != id {
			continue
		}
		if title != "" {
			t.app.utilityTab.title = title
		}
		if t.app.utilityTab.render == nil {
			t.app.utilityTab.render = render
			t.app.utilityTab.renderVersion++
		}
		s.activate(i)
		return
	}
	t := s.newTab("")
	t.app.utilityTab = &utilityTabState{id: id, title: title, render: render, renderVersion: 1}
	s.tabs = append(s.tabs, t)
	s.activate(s.indexOf(t))
}

// utilityTabView invokes the callback registered with the utility tab. The
// version key remounts its page when the same ID is opened with a new callback.
func (a *app) utilityTabView() {
	if a.utilityTab == nil {
		return
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.DynamicOn(live(func() uint64 { return a.utilityTab.renderVersion }), func(_ uint64) {
			if render := a.utilityTab.render; render != nil {
				render(a)
			}
		})
	})
}
