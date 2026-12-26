package app

import (
	"encoding/json"
	"slices"
	"strings"
)

// The pending value belongs to the app instance and is never saved as a name.
// It uses the existing per-page overrides map so an unsuccessful open cannot
// mutate a recent entry. The generation rejects canceled or superseded opens.
const professionalPendingOpenKey = "\x00professional-pending-open"

type professionalPendingOpen struct {
	Path       string `json:"path"`
	Alias      string `json:"alias"`
	Group      string `json:"group"`
	ClearGroup bool   `json:"clearGroup"`
	Generation uint64 `json:"generation"`
}

func (a *app) prepareProfessionalPendingOpen(path, alias, group string, clearGroup bool) {
	a.prepareProfessionalPendingOpenResolved(cleanRecentPath(path), alias, group, clearGroup)
}

// The caller may resolve the path off the UI thread before staging metadata.
func (a *app) prepareProfessionalPendingOpenResolved(path, alias, group string, clearGroup bool) {
	if a.recentNameOverrides == nil {
		a.recentNameOverrides = make(map[string]string)
	}
	pending := professionalPendingOpen{Path: path, Alias: strings.TrimSpace(alias), Group: strings.TrimSpace(group), Generation: a.generation + 1, ClearGroup: clearGroup}
	data, _ := json.Marshal(pending)
	a.recentNameOverrides[professionalPendingOpenKey] = string(data)
}

func (a *app) clearProfessionalPendingOpen() {
	delete(a.recentNameOverrides, professionalPendingOpenKey)
}

func (a *app) applyProfessionalPendingOpen(path string, claimed bool) {
	raw := a.recentNameOverrides[professionalPendingOpenKey]
	if raw == "" {
		return
	}
	var pending professionalPendingOpen
	if json.Unmarshal([]byte(raw), &pending) != nil {
		a.clearProfessionalPendingOpen()
		return
	}
	if cleanRecentPath(path) != pending.Path || (!claimed && a.generation != pending.Generation) {
		return
	}
	for i := range a.recentRepositories {
		repo := &a.recentRepositories[i]
		if repo.EditorOnly || cleanRecentPath(repo.Path) != pending.Path {
			continue
		}
		if pending.Alias != "" {
			repo.Name = recentNameForStorage(path, pending.Alias)
			a.setRecentName(path, repo.Name)
		}
		if pending.Group != "" || pending.ClearGroup {
			repo.Group = pending.Group
		}
		if pending.Alias != "" && a.onRecentRenamed != nil {
			a.onRecentRenamed(path, repo.Name)
		}
		a.clearProfessionalPendingOpen()
		if claimed {
			a.historyRevision++
			_ = saveRecentRepositories(a.dataDir(), a.recentRepositories)
		}
		return
	}
}

func (a *app) professionalCustomGroups() []string {
	seen := make(map[string]bool)
	var names []string
	for _, repo := range a.recentRepositories {
		name := strings.TrimSpace(repo.Group)
		if name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
