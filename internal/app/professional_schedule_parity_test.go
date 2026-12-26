package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type parityScheduleTestTimer struct {
	stopped bool
}

func (t *parityScheduleTestTimer) Stop() bool {
	wasStopped := t.stopped
	t.stopped = true
	return !wasStopped
}

type parityScheduleTestQueue struct {
	mu    sync.Mutex
	items []func()
}

func newParityScheduleTestQueue() *parityScheduleTestQueue {
	return &parityScheduleTestQueue{}
}

func (q *parityScheduleTestQueue) post(fn func()) {
	q.mu.Lock()
	q.items = append(q.items, fn)
	q.mu.Unlock()
}

func (q *parityScheduleTestQueue) drain() {
	for {
		q.mu.Lock()
		if len(q.items) == 0 {
			q.mu.Unlock()
			return
		}
		fn := q.items[0]
		q.items = q.items[1:]
		q.mu.Unlock()
		fn()
	}
}

func (q *parityScheduleTestQueue) waitReady(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		q.mu.Lock()
		ready := len(q.items) > 0
		q.mu.Unlock()
		if ready {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for scheduled task callback")
		}
		time.Sleep(time.Millisecond)
	}
}

func parityScheduleTestManager(t *testing.T, execute func(context.Context, professionalScheduleTask) (professionalScheduleExecutionResult, error)) (*professionalScheduleManager, professionalScheduleTask, string) {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	a := newApp(fakeOpener{})
	a.pathUserData = filepath.Join(root, "data")
	manager := newProfessionalScheduleManager(a, nil)
	manager.execute = execute
	task, err := manager.addTask(professionalScheduleTask{
		Kind:       professionalScheduleKindUpdate,
		Name:       "Morning sync",
		Repository: repo,
		Triggers:   []string{"09:00"},
		Strategy:   professionalScheduleStrategySyncOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	return manager, task, repo
}

func TestParityScheduleTriggersAndPersistence(t *testing.T) {
	got, err := parseProfessionalScheduleTriggers("18:30; 9:00；09:00")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ";") != "09:00;18:30" {
		t.Fatalf("parsed triggers = %v", got)
	}
	for _, invalid := range []string{"", "24:00", "09:60", "9:5", "09:00;;18:30", "aa:00"} {
		if _, err := parseProfessionalScheduleTriggers(invalid); err == nil {
			t.Fatalf("invalid trigger %q was accepted", invalid)
		}
	}
	loc := time.FixedZone("test", 3600)
	now := time.Date(2026, time.January, 2, 18, 30, 0, 0, loc)
	next, err := nextProfessionalScheduleTrigger(now, got)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, time.January, 3, 9, 0, 0, 0, loc)
	if !next.Equal(want) {
		t.Fatalf("next trigger = %v, want %v", next, want)
	}

	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	a := newApp(fakeOpener{})
	a.pathUserData = filepath.Join(root, "data")
	manager := newProfessionalScheduleManager(a, nil)
	saved, err := manager.addTask(professionalScheduleTask{
		Kind:       professionalScheduleKindUpdate,
		Name:       "Morning sync",
		Repository: repo,
		Triggers:   []string{"18:30; 9:00"},
		Strategy:   professionalScheduleStrategySyncOnly,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Enabled || saved.Status != professionalScheduleStatusDisabled {
		t.Fatalf("new task state = enabled %v, status %q", saved.Enabled, saved.Status)
	}
	info, err := os.Stat(professionalScheduleStorePath(a.pathUserData))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("store permissions = %o, want 600", info.Mode().Perm())
	}
	reloaded := newProfessionalScheduleManager(a, nil)
	tasks := reloaded.tasksSnapshot()
	if len(tasks) != 1 || tasks[0].Enabled || tasks[0].Status != professionalScheduleStatusDisabled {
		t.Fatalf("reloaded tasks = %+v", tasks)
	}

	damagedDir := filepath.Join(root, "damaged")
	if err := os.MkdirAll(damagedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	damagedPath := professionalScheduleStorePath(damagedDir)
	original := []byte("{not valid json")
	if err := os.WriteFile(damagedPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	badApp := newApp(fakeOpener{})
	badApp.pathUserData = damagedDir
	damaged := newProfessionalScheduleManager(badApp, nil)
	_, err = damaged.addTask(professionalScheduleTask{
		Kind: professionalScheduleKindUpdate, Name: "Replacement", Repository: repo,
		Triggers: []string{"09:00"}, Strategy: professionalScheduleStrategySyncOnly,
	})
	if !errors.Is(err, errProfessionalScheduleDamaged) {
		t.Fatalf("damaged store add error = %v", err)
	}
	after, err := os.ReadFile(damagedPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(original) {
		t.Fatal("damaged scheduled-task store was overwritten")
	}
}

func TestParitySchedulePageScopeFormCancelDelete(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	a := newApp(fakeOpener{})
	a.pathUserData = filepath.Join(root, "data")
	tt := ui.NewTester(func() {
		newUI()
		a.professionalSchedulePage()
	}, 1440, 1400)
	t.Cleanup(tt.Close)
	tt.Frame()
	frames := func() {
		for range 2 {
			redraw()
			tt.Frame()
		}
	}
	frames()

	for _, label := range []string{
		"App runtime scheduling only", "Task list", "New scheduled task",
		"Name", "Address", "Local path", "Trigger times", "Strategy", "Status", "Last sync", "Actions",
	} {
		if !tt.HasText(label) {
			t.Fatalf("page is missing text %q", label)
		}
	}
	nameHeader, nameOK := tt.Find("Name")
	actionHeader, actionOK := tt.Find("Actions")
	if !nameOK || !actionOK || nameHeader.Y != actionHeader.Y {
		t.Fatalf("task headings must share one row: name=%+v actions=%+v", nameHeader, actionHeader)
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Task name"); ok {
		t.Fatal("creation form should be closed initially")
	}
	if err := tt.Click("New scheduled task"); err != nil {
		t.Fatal(err)
	}
	frames()
	if tt.HasText("Task list") {
		t.Fatal("creation should replace the task list")
	}
	for _, label := range []string{"Task name", "Repository path", "Trigger times"} {
		if _, ok := tt.AccessByRole(ui.RoleTextField, label); !ok {
			t.Fatalf("page is missing text field %q", label)
		}
	}
	for _, label := range []string{"Scheduled branch lock", "Auto-stash and update", "Force update"} {
		info, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || !info.Disabled || info.Description == "" {
			t.Fatalf("unsupported option %q = found %v, disabled %v, description %q",
				label, ok, info.Disabled, info.Description)
		}
	}
	for _, label := range []string{"Scheduled update", "Sync data only", "Normal update"} {
		info, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || info.Disabled {
			t.Fatalf("supported option %q = found %v, disabled %v", label, ok, info.Disabled)
		}
	}

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	frames()
	if !tt.HasText(tr("Enter a task name.")) {
		t.Fatal("empty save did not show the task name error")
	}

	if err := tt.Click("Task name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Morning sync")
	if err := tt.Click("Repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(repo)
	if err := tt.Click("Trigger times"); err != nil {
		t.Fatal(err)
	}
	tt.Type("18:30; 9:00")
	frames()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	frames()
	manager := professionalScheduleManagerFor(a)
	if len(manager.tasksSnapshot()) != 0 {
		t.Fatal("Cancel saved a scheduled task")
	}
	if _, err := os.Stat(professionalScheduleStorePath(a.pathUserData)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Cancel wrote the store: %v", err)
	}
	if !tt.HasText("Task list") {
		t.Fatal("Cancel did not return to the task list")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Task name"); ok {
		t.Fatal("Cancel left the form open")
	}
	if err := tt.Click("New scheduled task"); err != nil {
		t.Fatal(err)
	}
	frames()

	if err := tt.Click("Task name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Morning sync")
	if err := tt.Click("Repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(repo)
	if err := tt.Click("Trigger times"); err != nil {
		t.Fatal(err)
	}
	tt.Type("18:30; 9:00")
	frames()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	frames()
	tasks := manager.tasksSnapshot()
	if !tt.HasText("Task list") {
		t.Fatal("Save did not return to the task list")
	}
	if len(tasks) != 1 || tasks[0].Enabled || tasks[0].Status != professionalScheduleStatusDisabled {
		t.Fatalf("saved task = %+v", tasks)
	}
	if strings.Join(tasks[0].Triggers, ";") != "09:00;18:30" {
		t.Fatalf("saved triggers = %v", tasks[0].Triggers)
	}
	for _, label := range []string{"Start scheduled task Morning sync", "Stop scheduled task Morning sync", "Delete scheduled task Morning sync"} {
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 1440 {
			t.Fatalf("saved task action %q is not visible: %+v", label, info)
		}
	}

	if err := tt.Click("Delete scheduled task Morning sync"); err != nil {
		t.Fatal(err)
	}
	frames()
	if !tt.HasText("Delete Morning sync?") {
		t.Fatal("Delete did not ask for confirmation")
	}
	if err := tt.Click("Cancel deleting scheduled task Morning sync"); err != nil {
		t.Fatal(err)
	}
	frames()
	if len(manager.tasksSnapshot()) != 1 {
		t.Fatal("cancelling deletion removed the task")
	}
	if err := tt.Click("Delete scheduled task Morning sync"); err != nil {
		t.Fatal(err)
	}
	frames()
	if err := tt.Click("Confirm delete scheduled task Morning sync"); err != nil {
		t.Fatal(err)
	}
	frames()
	if len(manager.tasksSnapshot()) != 0 {
		t.Fatal("confirmed deletion kept the task")
	}
}

func TestParityScheduleHomeAndShortcutEntry(t *testing.T) {
	a, tt, _ := recentTester(t)
	var gotID, gotTitle string
	var gotRender func(*app)
	a.openUtilityTab = func(id, title string, render func(*app)) {
		gotID, gotTitle, gotRender = id, title, render
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	button, ok := tt.AccessByRole(ui.RoleButton, "Scheduled tasks")
	if !ok || button.Disabled {
		t.Fatalf("Scheduled tasks home action = found %v, disabled %v", ok, button.Disabled)
	}
	if button.Description != tr("Configure scheduled Git syncs and safe updates in a separate tab.") {
		t.Fatalf("Scheduled tasks description = %q", button.Description)
	}
	if err := tt.Click("Scheduled tasks"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if gotID != "scheduled-tasks" || gotTitle != tr("Scheduled tasks") || gotRender == nil {
		t.Fatalf("utility tab callback = id %q title %q render %v", gotID, gotTitle, gotRender != nil)
	}

	h := menuTestApp(t)
	shortcutCalls := 0
	h.app.openUtilityTab = func(id, title string, render func(*app)) {
		if id != "scheduled-tasks" || render == nil {
			t.Fatalf("shortcut opened id %q render %v", id, render != nil)
		}
		shortcutCalls++
	}
	restoreChoosePatchPath := choosePatchPath
	choosePatchPath = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	t.Cleanup(func() { choosePatchPath = restoreChoosePatchPath })
	h.refresh()
	shortcut := boundKey{ui.Cmd, ui.KeyI}
	h.tester.Key(shortcut.mods, shortcut.key)
	h.refresh()
	wantShortcutCalls := 0
	if ui.Cmd != ui.Ctrl {
		wantShortcutCalls = 1
	}
	if shortcutCalls != wantShortcutCalls {
		t.Fatalf("Cmd+I opened scheduled tasks %d times, want %d", shortcutCalls, wantShortcutCalls)
	}

	custom := menuTestApp(t)
	customCalls := 0
	custom.app.openUtilityTab = func(string, string, func(*app)) { customCalls++ }
	custom.app.settings.KeyBindings = map[string][]string{
		"global/whitespace": {keyChordText(shortcut)},
	}
	custom.refresh()
	if !custom.app.keyIsCustomized(shortcut.mods, shortcut.key) {
		t.Fatal("customized Cmd+I binding was not recognized")
	}
	custom.tester.Key(shortcut.mods, shortcut.key)
	custom.refresh()
	if customCalls != 0 {
		t.Fatal("Cmd+I replaced a customized global shortcut")
	}
}

func TestParityScheduleStartStopDeleteAndErrorRedaction(t *testing.T) {
	started := make(chan struct{})
	manager, task, _ := parityScheduleTestManager(t, func(ctx context.Context, _ professionalScheduleTask) (professionalScheduleExecutionResult, error) {
		close(started)
		<-ctx.Done()
		return professionalScheduleExecutionResult{}, ctx.Err()
	})
	queue := newParityScheduleTestQueue()
	manager.post = queue.post
	var armed func()
	timer := &parityScheduleTestTimer{}
	manager.after = func(_ time.Duration, fn func()) professionalScheduleTimer {
		armed = fn
		return timer
	}
	if err := manager.startTask(task.ID); err != nil {
		t.Fatal(err)
	}
	running, _ := manager.task(task.ID)
	if !running.Enabled || running.Status != professionalScheduleStatusWaiting || armed == nil {
		t.Fatalf("started task = %+v, timer armed %v", running, armed != nil)
	}
	armed()
	queue.drain()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for scheduled execution")
	}
	running, _ = manager.task(task.ID)
	if running.Status != professionalScheduleStatusRunning {
		t.Fatalf("running status = %q", running.Status)
	}
	if err := manager.stopTask(task.ID); err != nil {
		t.Fatal(err)
	}
	queue.waitReady(t)
	queue.drain()
	stopped, _ := manager.task(task.ID)
	if stopped.Enabled || stopped.Status != professionalScheduleStatusStopped || !timer.stopped {
		t.Fatalf("stopped task = %+v, timer stopped %v", stopped, timer.stopped)
	}
	if err := manager.deleteTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if len(manager.tasksSnapshot()) != 0 {
		t.Fatal("deleteTask kept the task")
	}

	releaseError := make(chan struct{})
	errorManager, errorTask, _ := parityScheduleTestManager(t, func(context.Context, professionalScheduleTask) (professionalScheduleExecutionResult, error) {
		<-releaseError
		return professionalScheduleExecutionResult{}, errors.New("fatal: https://alice:supersecret@example.com/repo.git")
	})
	errorQueue := newParityScheduleTestQueue()
	errorManager.post = errorQueue.post
	var errorArmed func()
	errorManager.after = func(_ time.Duration, fn func()) professionalScheduleTimer {
		errorArmed = fn
		return &parityScheduleTestTimer{}
	}
	if err := errorManager.startTask(errorTask.ID); err != nil {
		t.Fatal(err)
	}
	errorArmed()
	errorQueue.drain()
	close(releaseError)
	errorQueue.waitReady(t)
	errorQueue.drain()
	failed, _ := errorManager.task(errorTask.ID)
	if failed.Status != professionalScheduleStatusFailed || !strings.Contains(failed.LastError, "[redacted]") ||
		strings.Contains(failed.LastError, "supersecret") || strings.Contains(failed.LastError, "alice:") {
		t.Fatalf("failed task error was not safely redacted: status %q, contains marker %v",
			failed.Status, strings.Contains(failed.LastError, "[redacted]"))
	}
}

func TestParityScheduleLocalBareRemoteSafety(t *testing.T) {
	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	work := filepath.Join(root, "work")
	other := filepath.Join(root, "other")
	runGitIn(t, root, "init", "--bare", remote)
	runGitIn(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	runGitIn(t, root, "clone", remote, work)
	runGitIn(t, work, "config", "user.name", "Schedule Test")
	runGitIn(t, work, "config", "user.email", "schedule@example.invalid")
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("initial\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, work, "add", "README.md")
	runGitIn(t, work, "commit", "-m", "initial")
	runGitIn(t, work, "push", "-u", "origin", "main")
	runGitIn(t, root, "clone", remote, other)
	runGitIn(t, other, "config", "user.name", "Schedule Test")
	runGitIn(t, other, "config", "user.email", "schedule@example.invalid")
	if err := os.WriteFile(filepath.Join(other, "README.md"), []byte("remote\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, other, "add", "README.md")
	runGitIn(t, other, "commit", "-m", "remote change")
	runGitIn(t, other, "push")
	remoteHead := strings.TrimSpace(runGitIn(t, other, "rev-parse", "HEAD"))

	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("local dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	headBefore := strings.TrimSpace(runGitIn(t, work, "rev-parse", "HEAD"))
	statusBefore := runGitIn(t, work, "status", "--porcelain")
	syncTask := professionalScheduleTask{
		Kind: professionalScheduleKindUpdate, Name: "Sync", Repository: work,
		Triggers: []string{"09:00"}, Strategy: professionalScheduleStrategySyncOnly,
	}
	syncResult, err := executeProfessionalScheduleTask(context.Background(), syncTask, defaultProfessionalScheduleExecutor())
	if err != nil {
		t.Fatal(err)
	}
	if syncResult.Remote != "origin" || strings.TrimSpace(runGitIn(t, work, "rev-parse", "HEAD")) != headBefore ||
		runGitIn(t, work, "status", "--porcelain") != statusBefore {
		t.Fatalf("sync-only changed local branch or worktree: remote %q", syncResult.Remote)
	}
	normalTask := syncTask
	normalTask.Name = "Update"
	normalTask.Strategy = professionalScheduleStrategyNormal
	if _, err := executeProfessionalScheduleTask(context.Background(), normalTask, defaultProfessionalScheduleExecutor()); !errors.Is(err, errProfessionalScheduleDirty) {
		t.Fatalf("dirty normal update error = %v", err)
	}
	runGitIn(t, work, "checkout", "--", "README.md")
	normalResult, err := executeProfessionalScheduleTask(context.Background(), normalTask, defaultProfessionalScheduleExecutor())
	if err != nil {
		t.Fatal(err)
	}
	if normalResult.Branch != "main" || strings.TrimSpace(runGitIn(t, work, "rev-parse", "HEAD")) != remoteHead {
		t.Fatalf("normal update result = %+v", normalResult)
	}
	if err := os.WriteFile(filepath.Join(work, "local.txt"), []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, work, "add", "local.txt")
	runGitIn(t, work, "commit", "-m", "local work")
	localHead := strings.TrimSpace(runGitIn(t, work, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(other, "README.md"), []byte("remote again\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, other, "add", "README.md")
	runGitIn(t, other, "commit", "-m", "remote again")
	runGitIn(t, other, "push")
	if _, err := executeProfessionalScheduleTask(context.Background(), normalTask, defaultProfessionalScheduleExecutor()); !errors.Is(err, errProfessionalScheduleDiverged) {
		t.Fatalf("diverged normal update error = %v", err)
	}
	if strings.TrimSpace(runGitIn(t, work, "rev-parse", "HEAD")) != localHead {
		t.Fatal("diverged update moved the local branch")
	}
	if _, err := os.Stat(filepath.Join(work, "local.txt")); err != nil {
		t.Fatalf("diverged update lost local work: %v", err)
	}
}

func TestParityScheduleTranslationsCoverSixLanguages(t *testing.T) {
	keys := []string{
		"Configure scheduled Git syncs and safe updates in a separate tab.",
		"Scheduled tasks", "Task list", "Sync data only", "Normal update",
		"Create a disabled task with New scheduled task. It runs only after you choose Start while ugitgo is open.",
		"Auto-stash and update", "Force update", "Scheduled branch lock",
		"Trigger times", "Task name",
		"App runtime scheduling only", "The scheduled task file is damaged; it was left untouched.",
		"Scheduled task failed: %s", "Use at most 32 trigger times.",
		"Update skipped because the branch has diverged from its upstream.",
		"Git needs credentials, but scheduled tasks cannot open a sign-in prompt. Check your credentials or SSH agent, then start the task again.",
	}
	for _, language := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range keys {
			if strings.TrimSpace(i18n.Translations[language][key]) == "" {
				t.Fatalf("missing %s translation for %q", language, key)
			}
		}
	}
}
