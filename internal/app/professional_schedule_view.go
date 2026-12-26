package app

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalSchedulePageState struct {
	app     *app
	window  *ui.Context
	manager *professionalScheduleManager

	kind          *ui.Signal[string]
	name          *ui.Signal[string]
	repository    *ui.Signal[string]
	triggers      *ui.Signal[string]
	strategy      *ui.Signal[string]
	formProblem   *ui.Signal[string]
	actionProblem *ui.Signal[string]
	confirming    *ui.Signal[string]
	showForm      *ui.Signal[bool]
	pageScroll    *ui.ScrollState
	pickSeq       atomic.Uint64
}

func newProfessionalSchedulePageState(a *app, window *ui.Context,
	manager *professionalScheduleManager) *professionalSchedulePageState {
	return &professionalSchedulePageState{
		app:           a,
		window:        window,
		manager:       manager,
		kind:          ui.NewSignal(string(professionalScheduleKindUpdate)),
		name:          ui.NewSignal(""),
		repository:    ui.NewSignal(""),
		triggers:      ui.NewSignal(""),
		strategy:      ui.NewSignal(string(professionalScheduleStrategySyncOnly)),
		formProblem:   ui.NewSignal(""),
		actionProblem: ui.NewSignal(""),
		confirming:    ui.NewSignal(""),
		showForm:      ui.NewSignal(false),
		pageScroll:    ui.NewScrollState(),
	}
}

func (a *app) professionalSchedulePage() {
	a.attachUI()
	window := ui.Current()
	manager := professionalScheduleManagerFor(a)
	state := newProfessionalSchedulePageState(a, window, manager)
	ui.OnCleanup(safeEvent0(func() { state.pickSeq.Add(1) }))

	ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.MinHeight(0), st.Gap(0),
		st.Background(st.Palette.Background)).Children(func() {
		state.header()
		ui.Divider()
		ui.ScrollView().TrackScroll(state.pageScroll).Label(tr("Scheduled tasks")).Style(st.Grow(1), st.Width(st.Fill), st.MinHeight(0)).Children(func() {
			ui.Column().Style(st.Width(st.Fill), st.MaxWidth(1280), st.Gap(14), st.Padding(16, 18)).Children(func() {
				state.actionProblemView()
				ui.Show(state.showForm, state.formView, func() {
					state.scopeView()
					state.taskListView()
				})
			})
		})
	})
}

func (s *professionalSchedulePageState) header() {
	ui.Row().Role(ui.RoleToolbar).Style(st.Width(st.Fill), st.Height(56), st.NoShrink(true),
		st.Align(st.Center), st.Gap(10), st.Padding(0, 14)).Children(func() {
		back := navButton(tr("Back")).Label(tr("Back")).Tooltip(tr("Return to the previous tab"))
		back.OnClick(handler(s.leave))
		ui.Column().Style(st.Grow(1), st.MinWidth(0), st.Gap(1)).Children(func() {
			ui.Text(tr("Scheduled tasks")).Style(st.FontSize(17), st.FontWeight(st.Bold), st.SingleLine(true))
			ui.Text(tr("Manage local Git tasks that run only while ugitgo is open.")).
				Style(st.FontSize(12), st.TextColor(st.Palette.TextMuted), st.SingleLine(true))
		})
	})
}

func (s *professionalSchedulePageState) leave() {
	if s.app.closeTab != nil {
		s.app.closeTab()
		return
	}
	if s.app.openHomeTab != nil {
		s.app.openHomeTab()
		return
	}
	s.actionProblem.Set(tr("Return is unavailable in this window."))
	redraw()
}

func professionalScheduleCard() ui.Element {
	return ui.Column().Style(st.Width(st.Fill), st.Gap(10), st.Padding(14), st.Background(st.Palette.Surface),
		st.BorderWidth(1), st.BorderColor(st.Palette.Border.Alpha(0.75)),
		themed(func(t *ui.Theme) st.Attr { return st.Radius(t.Radius) }))
}

func (s *professionalSchedulePageState) actionProblemView() {
	ui.Show(liveBool(func() bool { return s.actionProblem.Get() != "" }), func() {
		ui.Column().Style(st.Width(st.Fill), st.Padding(10, 12), st.Background(st.Palette.Danger.Alpha(0.1)),
			st.BorderWidth(1), st.BorderColor(st.Palette.Danger.Alpha(0.4)),
			themed(func(t *ui.Theme) st.Attr { return st.Radius(t.Radius) })).Children(func() {
			ui.Text(live(func() string { return s.actionProblem.Get() })).Selectable().
				Style(st.TextColor(st.Palette.Danger))
		})
	})
}

func (s *professionalSchedulePageState) scopeView() {
	professionalScheduleCard().Children(func() {
		ui.Text(tr("App runtime scheduling only")).Style(st.FontSize(14), st.FontWeight(st.Bold))
		ui.Text(tr("Tasks are stored locally and run only while ugitgo is open. No background system jobs or startup items are created.")).
			Style(smallText(1), st.TextColor(st.Palette.TextMuted))
		ui.Text(tr("New tasks start disabled. Choose Start explicitly before scheduled runs are allowed.")).
			Style(smallText(1), st.TextColor(st.Palette.TextMuted))
		ui.Text(tr("While a task is running, Sync data only fetches into remote-tracking refs. Normal update may fast-forward the current branch only when it is clean, unchanged, and not diverged.")).
			Style(smallText(1), st.TextColor(st.Palette.TextMuted))
		ui.Text(tr("Starting a task gives it permission to write to the selected local repository for this app session.")).
			Style(smallText(1), st.TextColor(st.Palette.TextMuted))
	})
}

func (s *professionalSchedulePageState) taskListView() {
	professionalScheduleCard().Children(func() {
		ui.Row().Style(st.Width(st.Fill), st.Align(st.Center), st.Gap(8)).Children(func() {
			ui.Text(tr("Task list")).Style(st.FontSize(14), st.FontWeight(st.Bold), st.Grow(1))
			create := navButton(tr("New scheduled task")).Label(tr("New scheduled task"))
			create.OnClick(handler(func() {
				s.resetForm()
				s.actionProblem.Set("")
				s.confirming.Set("")
				s.showForm.Set(true)
				s.pageScroll.ScrollTo(0, 0)
				redraw()
			}))
		})
		ui.Show(live(func() bool { return s.manager.problem != nil }), func() {
			problem := live(func() string { return professionalScheduleErrorText(s.manager.problem) })
			ui.Column().Style(st.Width(st.Fill), st.Padding(9, 11), st.Background(st.Palette.Danger.Alpha(0.1)),
				st.BorderWidth(1), st.BorderColor(st.Palette.Danger.Alpha(0.4)),
				themed(func(t *ui.Theme) st.Attr { return st.Radius(t.Radius) })).Children(func() {
				ui.Text(problem).Selectable().Style(st.TextColor(st.Palette.Danger))
			})
		})
		ui.ScrollView().Style(st.Width(st.Fill), st.MinWidth(0), st.NoShrink(true), st.Direction(st.Horizontal), st.Overflow(st.ScrollX)).Children(func() {
			ui.Column().Style(st.Width(1168), st.NoShrink(true)).Children(func() {
				ui.Row().Style(st.Width(st.Fill), st.Gap(12), st.NoWrap(true), st.Padding(0, 4),
					st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border)).Children(func() {
					professionalScheduleHeaderCell(tr("Name"), 120)
					professionalScheduleHeaderCell(tr("Address"), 140)
					professionalScheduleHeaderCell(tr("Local path"), 165)
					professionalScheduleHeaderCell(tr("Trigger times"), 95)
					professionalScheduleHeaderCell(tr("Strategy"), 100)
					professionalScheduleHeaderCell(tr("Status"), 75)
					professionalScheduleHeaderCell(tr("Last sync"), 95)
					professionalScheduleHeaderCell(tr("Actions"), 280)
				})
				ui.DynamicOn(live(func() uint64 { return s.manager.version }), func(_ uint64) {
					for _, task := range s.manager.tasksSnapshot() {
						s.taskRow(task)
					}
				})
			})
		})
		ui.Show(live(func() bool { _ = s.manager.version; return len(s.manager.tasksSnapshot()) == 0 }), func() {
			ui.Column().Style(st.Width(st.Fill), st.Padding(12, 4), st.Gap(4)).Children(func() {
				ui.Text(tr("No scheduled tasks yet.")).Style(st.FontWeight(st.Bold))
				ui.Text(tr("Create a disabled task with New scheduled task. It runs only after you choose Start while ugitgo is open.")).
					Style(smallText(1), st.TextColor(st.Palette.TextMuted))
			})
		})
	})
}

func professionalScheduleHeaderCell(label string, width float32) ui.Element {
	return ui.Text(label).Style(st.Width(width), st.NoShrink(true), st.FontSize(12),
		st.FontWeight(st.Bold), st.TextColor(st.Palette.TextMuted), st.SingleLine(true))
}

func (s *professionalSchedulePageState) taskRow(task professionalScheduleTask) {
	ui.Column().Style(st.Width(st.Fill), st.Gap(6), st.Padding(8, 4),
		st.BorderWidth(0, 0, 1, 0), st.BorderColor(st.Palette.Border.Alpha(0.55))).Children(func() {
		ui.Row().Style(st.Width(st.Fill), st.Gap(12), st.NoWrap(true), st.Align(st.Start)).Children(func() {
			ui.Column().Style(st.Width(120), st.NoShrink(true), st.Gap(2)).Children(func() {
				ui.Text(task.Name).Style(st.Width(st.Fill), st.MinWidth(0), st.FontWeight(st.Bold), st.SingleLine(true), st.Ellipsis("…")).Tooltip(task.Name)
				ui.Text(trf("Type: %s", professionalScheduleKindText(task.Kind))).
					Style(st.Width(st.Fill), st.MinWidth(0), smallText(1), st.TextColor(st.Palette.TextMuted), st.SingleLine(true), st.Ellipsis("…"))
			})
			professionalScheduleValueCell(task.Address, tr("Resolved on first run"), 140)
			professionalScheduleValueCell(task.Repository, tr("Not set"), 165)
			professionalScheduleValueCell(strings.Join(task.Triggers, "; "), tr("Not set"), 95)
			professionalScheduleValueCell(professionalScheduleStrategyText(task.Strategy), tr("Not set"), 100)
			professionalScheduleStatusCell(task.Status)
			professionalScheduleValueCell(professionalScheduleLastSyncText(task.LastSync), tr("Never"), 95)
			s.taskActions(task)
		})
		if task.LastError != "" {
			ui.Text(task.LastError).Selectable().Tooltip(task.LastError).
				Style(smallText(1), st.TextColor(st.Palette.Danger))
		}
	})
}

func professionalScheduleValueCell(value, fallback string, width float32) ui.Element {
	if strings.TrimSpace(value) == "" {
		value = fallback
	}
	return ui.Text(value).Style(st.Width(width), st.NoShrink(true), st.SingleLine(true), st.Ellipsis("…")).Tooltip(value)
}

func professionalScheduleStatusCell(status string) ui.Element {
	text := professionalScheduleStatusText(status)
	color := st.Palette.TextMuted
	switch status {
	case professionalScheduleStatusWaiting, professionalScheduleStatusRunning:
		color = st.Palette.Accent
	case professionalScheduleStatusSucceeded:
		color = st.Palette.Success
	case professionalScheduleStatusFailed:
		color = st.Palette.Danger
	}
	return ui.Text(text).Style(st.Width(75), st.NoShrink(true), st.SingleLine(true), st.Ellipsis("…"), st.TextColor(color))
}

func professionalScheduleLastSyncText(at time.Time) string {
	if at.IsZero() {
		return tr("Never")
	}
	return at.Local().Format("2006-01-02 15:04")
}

func (s *professionalSchedulePageState) taskActions(task professionalScheduleTask) ui.Element {
	return ui.Column().Style(st.Width(280), st.NoShrink(true)).Children(func() {
		ui.DynamicOn(s.confirming.Get, func(id string) {
			if id == task.ID {
				ui.Text(trf("Delete %s?", task.Name)).Style(smallText(1), st.FontWeight(st.Bold), st.SingleLine(true))
				ui.Row().Style(st.Width(st.Fill), st.Gap(6), st.NoWrap(true)).Children(func() {
					confirm := navButton(tr("Delete task")).Label(trf("Confirm delete scheduled task %s", task.Name)).
						Tooltip(tr("Permanently remove this scheduled task."))
					confirm.OnClick(handler(func() { s.deleteTask(task.ID) }))
					cancel := navButton(tr("Cancel")).Label(trf("Cancel deleting scheduled task %s", task.Name)).
						Tooltip(tr("Keep this scheduled task."))
					cancel.OnClick(handler(func() { s.confirming.Set(""); redraw() }))
				})
				return
			}
			ui.Row().Style(st.Width(st.Fill), st.Gap(6), st.NoWrap(true)).Children(func() {
				start := navButton(tr("Start")).Label(trf("Start scheduled task %s", task.Name)).
					Tooltip(tr("Allow this task to run on its schedule while ugitgo is open.")).
					Disabled(task.Enabled)
				start.OnClick(handler(func() { s.startTask(task.ID) }))
				stop := navButton(tr("Stop")).Label(trf("Stop scheduled task %s", task.Name)).
					Tooltip(tr("Cancel this task's timer and any run in progress.")).
					Disabled(!task.Enabled)
				stop.OnClick(handler(func() { s.stopTask(task.ID) }))
				remove := navButton(tr("Delete")).Label(trf("Delete scheduled task %s", task.Name)).
					Tooltip(tr("Ask for confirmation before deleting this task."))
				remove.OnClick(handler(func() {
					s.actionProblem.Set("")
					s.confirming.Set(task.ID)
					redraw()
				}))
			})
		})
	})
}

func (s *professionalSchedulePageState) startTask(id string) {
	if err := s.manager.startTask(id); err != nil {
		s.actionProblem.Set(professionalScheduleErrorText(err))
	} else {
		s.actionProblem.Set("")
	}
	s.confirming.Set("")
	redraw()
}

func (s *professionalSchedulePageState) stopTask(id string) {
	if err := s.manager.stopTask(id); err != nil {
		s.actionProblem.Set(professionalScheduleErrorText(err))
	} else {
		s.actionProblem.Set("")
	}
	s.confirming.Set("")
	redraw()
}

func (s *professionalSchedulePageState) deleteTask(id string) {
	if err := s.manager.deleteTask(id); err != nil {
		s.actionProblem.Set(professionalScheduleErrorText(err))
	} else {
		s.actionProblem.Set("")
	}
	s.confirming.Set("")
	redraw()
}

func (s *professionalSchedulePageState) formView() {
	professionalScheduleCard().Children(func() {
		ui.Text(tr("New scheduled task")).Style(st.FontSize(14), st.FontWeight(st.Bold))
		ui.Text(tr("New tasks start disabled. Choose Start in the list when you are ready to allow scheduled runs.")).
			Style(smallText(1), st.TextColor(st.Palette.TextMuted))

		ui.Field(tr("Task type"), func() {
			ui.RadioGroup(func() {
				updateLabel := tr("Scheduled update")
				updateDetail := tr("Fetch on schedule, and optionally fast-forward the current branch.")
				ui.Radio(s.kind, string(professionalScheduleKindUpdate), updateLabel).
					Description(updateDetail).Tooltip(updateDetail)
				lockLabel := tr("Scheduled branch lock")
				lockDetail := tr("Not supported yet. Branch locking is disabled in this build.")
				ui.Radio(s.kind, string(professionalScheduleKindBranchLock), lockLabel).
					Disabled(true).Description(lockDetail).Tooltip(lockDetail)
				ui.Text(lockDetail).Style(smallText(1), st.TextColor(st.Palette.TextMuted))
			}).Label(tr("Task type")).Style(st.Width(st.Fill), st.Gap(7))
		}).Description(tr("Scheduled update is available. Branch locking is shown for clarity but is disabled."))

		ui.DynamicOn(func() bool { return s.window.Size().Get().Width < 720 }, func(narrow bool) {
			fields := func() { s.nameField(narrow); s.repositoryField(narrow) }
			if narrow {
				ui.Column().Style(st.Width(st.Fill), st.MinWidth(0), st.Gap(12)).Children(fields)
			} else {
				ui.Row().Style(st.Width(st.Fill), st.Gap(12), st.Align(st.Start)).Children(fields)
			}
		})

		ui.Field(tr("Trigger times"), func() {
			input := textInput(s.triggers)
			input.Label(tr("Trigger times")).
				Placeholder(tr("24-hour times separated by semicolons, for example 09:00; 18:30"))
			input.OnSubmit(handler(s.saveTask))
			recordedField(input.Element).Label(tr("Trigger times")).Style(st.Width(st.Fill), st.MinWidth(0))
		}).Style(st.Width(st.Fill), st.MaxWidth(620)).
			Description(tr("Separate multiple times with semicolons. Use 24-hour HH:MM format."))

		ui.Field(tr("Update strategy"), func() {
			ui.RadioGroup(func() {
				syncLabel := tr("Sync data only")
				syncDetail := tr("Fetch remote data without changing the current branch, index, or working files.")
				ui.Radio(s.strategy, string(professionalScheduleStrategySyncOnly), syncLabel).
					Description(syncDetail).Tooltip(syncDetail)
				ui.Text(syncDetail).Style(smallText(1), st.TextColor(st.Palette.TextMuted))

				normalLabel := tr("Normal update")
				normalDetail := tr("Fetch and fast-forward the current branch only when the repository is clean and has not diverged. Hooks and branch protection are respected.")
				ui.Radio(s.strategy, string(professionalScheduleStrategyNormal), normalLabel).
					Description(normalDetail).Tooltip(normalDetail)
				ui.Text(normalDetail).Style(smallText(1), st.TextColor(st.Palette.TextMuted))

				stashLabel := tr("Auto-stash and update")
				stashDetail := tr("Not supported yet. It could modify or stash uncommitted work.")
				ui.Radio(s.strategy, string(professionalScheduleStrategyAutoStash), stashLabel).
					Disabled(true).Description(stashDetail).Tooltip(stashDetail)
				ui.Text(stashDetail).Style(smallText(1), st.TextColor(st.Palette.TextMuted))

				forceLabel := tr("Force update")
				forceDetail := tr("Not supported yet. It could bypass branch protection or overwrite local history.")
				ui.Radio(s.strategy, string(professionalScheduleStrategyForce), forceLabel).
					Disabled(true).Description(forceDetail).Tooltip(forceDetail)
				ui.Text(forceDetail).Style(smallText(1), st.TextColor(st.Palette.TextMuted))
			}).Label(tr("Update strategy")).Style(st.Width(st.Fill), st.MaxWidth(860), st.Gap(8))
		}).Description(tr("Only Sync data only and Normal update are supported. The other strategies are disabled."))

		fieldProblem(func() string { return s.formProblem.Get() })

		ui.Row().Style(st.Width(st.Fill), st.Gap(8), st.Align(st.Center), st.Wrap(true)).Children(func() {
			save := navPrimaryButton(tr("Save")).Label(tr("Save")).Tooltip(tr("Save this task as disabled. Nothing runs until you choose Start."))
			save.OnClick(handler(s.saveTask))
			cancel := navButton(tr("Cancel")).Label(tr("Cancel")).Tooltip(tr("Clear the form without saving a task."))
			cancel.OnClick(handler(s.cancelForm))
		})
	})
}

func (s *professionalSchedulePageState) nameField(narrow bool) {
	field := ui.Field(tr("Task name"), func() {
		input := textInput(s.name)
		input.Label(tr("Task name")).Placeholder(tr("Morning sync"))
		input.OnSubmit(handler(s.saveTask))
		recordedField(input.Element).Label(tr("Task name")).Style(st.Width(st.Fill), st.MinWidth(0))
	}).Style(st.Grow(1), st.MinWidth(0))
	if narrow {
		field.Style(st.Width(st.Fill))
	} else {
		field.Style(st.Basis(0))
	}
}

func (s *professionalSchedulePageState) repositoryField(narrow bool) {
	field := ui.Field(tr("Repository path"), func() {
		ui.Row().Style(st.Width(st.Fill), st.MinWidth(0), st.Align(st.Center), st.Gap(6)).Children(func() {
			input := textInput(s.repository)
			input.Label(tr("Repository path")).Placeholder(tr("Absolute path to a local Git repository"))
			input.OnSubmit(handler(s.saveTask))
			recordedField(input.Element).Label(tr("Repository path")).Style(st.Grow(1), st.MinWidth(0))
			choose := navButton(tr("Choose folder")).Label(tr("Choose local Git repository folder"))
			choose.Tooltip(tr("Select an existing local Git repository folder without creating directories.")).Style(st.NoShrink(true))
			choose.OnClick(handler(s.chooseRepository))
		})
	}).Style(st.Grow(1.4), st.MinWidth(0)).
		Description(tr("Use an existing local Git repository folder. Remote workspaces and jj repositories are not supported."))
	if narrow {
		field.Style(st.Width(st.Fill))
	} else {
		field.Style(st.Basis(0))
	}
}

func (s *professionalSchedulePageState) chooseRepository() {
	state := s
	state.pickSeq.Add(1)
	token := state.pickSeq.Load()
	options := mygo.OpenDialogOptions{
		Parent:            state.app.window,
		Title:             tr("Choose local Git repository"),
		DefaultPath:       strings.TrimSpace(state.repository.Peek()),
		ButtonLabel:       tr("Choose folder"),
		Directory:         true,
		CreateDirectories: false,
	}
	go func() {
		defer state.app.recoverBackground()
		paths, err := chooseRepositoryFolder(options)
		state.window.Post(safeEvent0(func() {
			if state.pickSeq.Load() != token {
				return
			}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				state.formProblem.Set(tr("Could not choose a local repository folder."))
				redraw()
				return
			}
			if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
				return
			}
			state.repository.Set(paths[0])
			state.formProblem.Set("")
			redraw()
		}))
	}()
}

func (s *professionalSchedulePageState) saveTask() {
	task := professionalScheduleTask{
		Kind:       professionalScheduleKind(s.kind.Peek()),
		Name:       s.name.Peek(),
		Repository: s.repository.Peek(),
		Triggers:   []string{s.triggers.Peek()},
		Strategy:   professionalScheduleStrategy(s.strategy.Peek()),
	}
	_, err := s.manager.addTask(task)
	if err != nil {
		s.formProblem.Set(professionalScheduleErrorText(err))
		s.actionProblem.Set("")
		redraw()
		return
	}
	s.formProblem.Set("")
	s.actionProblem.Set("")
	s.resetForm()
	s.showForm.Set(false)
	s.pageScroll.ScrollTo(0, 0)
	redraw()
}

func (s *professionalSchedulePageState) resetForm() {
	s.kind.Set(string(professionalScheduleKindUpdate))
	s.name.Set("")
	s.repository.Set("")
	s.triggers.Set("")
	s.strategy.Set(string(professionalScheduleStrategySyncOnly))
	s.formProblem.Set("")
	s.pickSeq.Add(1)
}

func (s *professionalSchedulePageState) cancelForm() {
	s.resetForm()
	s.showForm.Set(false)
	s.pageScroll.ScrollTo(0, 0)
	s.actionProblem.Set("")
	s.confirming.Set("")
	redraw()
}

func professionalScheduleKindText(kind professionalScheduleKind) string {
	switch kind {
	case professionalScheduleKindUpdate:
		return tr("Scheduled update")
	case professionalScheduleKindBranchLock:
		return tr("Scheduled branch lock")
	default:
		return tr("Unknown task type")
	}
}

func professionalScheduleStrategyText(strategy professionalScheduleStrategy) string {
	switch strategy {
	case professionalScheduleStrategySyncOnly:
		return tr("Sync data only")
	case professionalScheduleStrategyNormal:
		return tr("Normal update")
	case professionalScheduleStrategyAutoStash:
		return tr("Auto-stash and update")
	case professionalScheduleStrategyForce:
		return tr("Force update")
	default:
		return tr("Unknown strategy")
	}
}

func professionalScheduleStatusText(status string) string {
	switch status {
	case professionalScheduleStatusDisabled:
		return tr("Disabled")
	case professionalScheduleStatusWaiting:
		return tr("Waiting")
	case professionalScheduleStatusRunning:
		return tr("Running")
	case professionalScheduleStatusSucceeded:
		return tr("Succeeded")
	case professionalScheduleStatusFailed:
		return tr("Failed")
	case professionalScheduleStatusStopped:
		return tr("Stopped")
	default:
		return tr("Unknown status")
	}
}
