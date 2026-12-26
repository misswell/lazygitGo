package app

import (
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

const (
	managerAll = iota
	managerActive
	managerInactive
)

type professionalBranchManager struct {
	root                 string
	generation, snapshot uint64
	cutoff               int64
	remote               bool
	activity             int
	query                string
	checked              map[string]bool
}

type managedBranch struct {
	ref, tracking, subject, author string
	unix                           int64
	current, protected, remote     bool
	source, remoteIndex            int
}

type managedBranchList struct {
	rows    []managedBranch
	counts  [3]int
	unknown int
}

func (a *app) openProfessionalBranchManager() {
	if !a.professionalShortcutBranchReady() || a.modalOpen() || a.professionalBranchSwitch.open ||
		a.shellOverlayOpen != nil && a.shellOverlayOpen() {
		return
	}
	a.branchManager = &professionalBranchManager{
		root: a.snapshot.Root, generation: a.generation, snapshot: a.snapshotSeq,
		cutoff:  time.Now().Add(-branchStaleDays * 24 * time.Hour).Unix(),
		checked: make(map[string]bool),
	}
	a.requestBranchTips(false)
	redraw()
}

// The manager reads the snapshot directly. Drawer filters, folder expansion
// and the drawer's independent batch selection must not affect its targets.
func (m *professionalBranchManager) list(a *app) *managedBranchList {
	result := &managedBranchList{}
	query := strings.TrimSpace(m.query)
	add := func(row managedBranch) {
		if a.branchTipsSeq == a.snapshotSeq {
			if tip, ok := a.branchTips[row.ref]; ok {
				row.unix, row.author = tip.Unix, tip.Author
				if tip.Subject != "" {
					row.subject = tip.Subject
				}
			}
		}
		if row.current && row.unix == 0 && len(a.snapshot.Commits) > 0 {
			if head := a.snapshot.Commits[0]; head.Hash != "" && head.Hash == a.snapshot.HeadHash {
				row.unix, row.author, row.subject = head.UnixTimestamp, head.AuthorName, head.Subject
			}
		}
		if query != "" && !containsFold(row.ref, query) && !containsFold(row.tracking, query) &&
			!containsFold(row.subject, query) && !containsFold(row.author, query) {
			return
		}
		result.counts[managerAll]++
		activity := managerAll
		switch {
		case row.unix <= 0:
			result.unknown++
		case row.unix < m.cutoff:
			activity = managerInactive
		default:
			activity = managerActive
		}
		if activity != managerAll {
			result.counts[activity]++
		}
		if m.activity == managerAll || m.activity == activity {
			result.rows = append(result.rows, row)
		}
	}
	tracking := map[string]string{}
	currentUpstream := ""
	for i, b := range a.snapshot.Branches {
		if b.Name == "" || b.DetachedHead {
			continue
		}
		current := b.Head || b.Name == a.snapshot.Branch
		up := upstreamName(b)
		if !m.remote {
			add(managedBranch{ref: b.Name, tracking: up, subject: b.Subject, source: i, current: current,
				protected: current || a.professionalBranchCheckedOutElsewhere(b.Name)})
			continue
		}
		if up != "" {
			if current {
				currentUpstream = up
			}
			if tracking[up] != "" {
				tracking[up] += ", "
			}
			tracking[up] += b.Name
		}
	}
	if m.remote {
		for i, remote := range a.snapshot.Remotes {
			for j, b := range remote.Branches {
				if b.Name == "" || b.Name == "HEAD" {
					continue
				}
				ref := remote.Name + "/" + b.Name
				add(managedBranch{ref: ref, remote: true, source: j, remoteIndex: i, tracking: tracking[ref],
					protected: ref == currentUpstream || isRemoteDefault(remote, b)})
			}
		}
	}
	return result
}

func (m *professionalBranchManager) valid(a *app) bool {
	_, capable := a.session.(repository.BranchRemoteSession)
	return capable && a.branchManager == m && a.confirm == nil && a.professionalShortcutBranchReady() &&
		m.root == a.snapshot.Root && m.generation == a.generation && m.snapshot == a.snapshotSeq
}

func (row managedBranch) entry(a *app) remoteBranchEntry {
	remote := a.snapshot.Remotes[row.remoteIndex]
	return remoteBranchEntry{remote: remote, branch: remote.Branches[row.source]}
}

// Recompute the visible set when the action runs. No hidden checkbox or
// stale row can enter a confirmation, even after a search or scope change.
func (m *professionalBranchManager) deleteChecked(a *app) {
	if !m.valid(a) {
		return
	}
	var local []repository.Branch
	var remote []remoteBranchEntry
	for _, row := range m.list(a).rows {
		if row.protected || !m.checked[row.ref] {
			continue
		}
		if row.remote {
			remote = append(remote, row.entry(a))
		} else {
			local = append(local, a.snapshot.Branches[row.source])
		}
	}
	if len(local)+len(remote) == 0 {
		return
	}
	a.branchManager = nil
	finished := func() { clear(m.checked) }
	if m.remote {
		a.confirmRemoteBranchBatch(remote, finished)
	} else {
		a.confirmLocalBranchBatch(local, false, false, finished)
	}
}
