package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
	"github.com/egoist/mygo/ui"
)

const (
	professionalScheduleStoreVersion = 1
	professionalScheduleStoreName    = "scheduled-tasks.json"
	professionalScheduleStoreLimit   = 1 << 20
	professionalScheduleMaxTasks     = 256
	professionalScheduleMaxTriggers  = 32
	professionalScheduleMaxNameRunes = 120
	professionalScheduleMaxPathBytes = 4096
)

type professionalScheduleKind string

const (
	professionalScheduleKindUpdate     professionalScheduleKind = "update"
	professionalScheduleKindBranchLock professionalScheduleKind = "branch-lock"
)

type professionalScheduleStrategy string

const (
	professionalScheduleStrategySyncOnly  professionalScheduleStrategy = "sync-only"
	professionalScheduleStrategyNormal    professionalScheduleStrategy = "normal"
	professionalScheduleStrategyAutoStash professionalScheduleStrategy = "auto-stash"
	professionalScheduleStrategyForce     professionalScheduleStrategy = "force"
)

const (
	professionalScheduleStatusDisabled  = "disabled"
	professionalScheduleStatusWaiting   = "waiting"
	professionalScheduleStatusRunning   = "running"
	professionalScheduleStatusSucceeded = "succeeded"
	professionalScheduleStatusFailed    = "failed"
	professionalScheduleStatusStopped   = "stopped"
)

var (
	errProfessionalScheduleName           = errors.New("Enter a task name.")
	errProfessionalScheduleRepository     = errors.New("Choose an existing local Git repository folder.")
	errProfessionalScheduleTriggersEmpty  = errors.New("Enter at least one trigger time.")
	errProfessionalScheduleTriggerFormat  = errors.New("Use 24-hour HH:MM times separated by semicolons, for example 09:00; 18:30.")
	errProfessionalScheduleTriggerRange   = errors.New("Each trigger time must be between 00:00 and 23:59.")
	errProfessionalScheduleTriggerCount   = errors.New("Use at most 32 trigger times.")
	errProfessionalScheduleBranchLock     = errors.New("Scheduled branch locking is not supported yet.")
	errProfessionalScheduleStrategy       = errors.New("Choose the sync data only or normal update strategy.")
	errProfessionalScheduleMaxTasks       = errors.New("This list already has the maximum number of scheduled tasks.")
	errProfessionalScheduleStorage        = errors.New("Scheduled task storage is unavailable in this window.")
	errProfessionalScheduleLoad           = errors.New("Could not load scheduled tasks.")
	errProfessionalScheduleSave           = errors.New("Could not save scheduled tasks.")
	errProfessionalScheduleDamaged        = errors.New("The scheduled task file is damaged; it was left untouched.")
	errProfessionalScheduleMissing        = errors.New("The scheduled task no longer exists.")
	errProfessionalScheduleUnexpected     = errors.New("Scheduled task stopped unexpectedly.")
	errProfessionalScheduleGit            = errors.New("The scheduled Git command failed.")
	errProfessionalScheduleOpenRepository = errors.New("Could not open the local Git repository.")
	errProfessionalScheduleJJ             = errors.New("Scheduled Git updates are not supported for jj repositories.")
	errProfessionalScheduleBusy           = errors.New("Update skipped while another Git operation is in progress.")
	errProfessionalScheduleDirty          = errors.New("Update skipped because the repository has uncommitted changes.")
	errProfessionalScheduleDetached       = errors.New("Update skipped because the repository is not on a local branch with commits.")
	errProfessionalScheduleNoUpstream     = errors.New("Update skipped because the current branch has no upstream.")
	errProfessionalScheduleUpstreamGone   = errors.New("Update skipped because the upstream branch is gone.")
	errProfessionalScheduleDiverged       = errors.New("Update skipped because the branch has diverged from its upstream.")
	errProfessionalScheduleUnknownStatus  = errors.New("Update skipped because the upstream tracking status could not be determined.")
	errProfessionalScheduleChanged        = errors.New("Update skipped because the branch or upstream changed during the run.")
	errProfessionalScheduleRemoteChoice   = errors.New("Could not determine which remote to sync for this branch.")
	errProfessionalScheduleUnsafeRemote   = errors.New("The configured remote name is not safe for a scheduled task.")
	errProfessionalScheduleUnsafeBranch   = errors.New("The configured branch name is not safe for a scheduled task.")
)

var professionalScheduleRunTimeout = 30 * time.Second

type professionalScheduleTask struct {
	ID         string                       `json:"id"`
	Kind       professionalScheduleKind     `json:"kind"`
	Name       string                       `json:"name"`
	Repository string                       `json:"repository"`
	Remote     string                       `json:"remote,omitempty"`
	Address    string                       `json:"address,omitempty"`
	Branch     string                       `json:"branch,omitempty"`
	Triggers   []string                     `json:"triggerTimes"`
	Strategy   professionalScheduleStrategy `json:"strategy"`
	Enabled    bool                         `json:"enabled"`
	Status     string                       `json:"status"`
	LastSync   time.Time                    `json:"lastSync,omitempty"`
	LastError  string                       `json:"lastError,omitempty"`
}

type professionalScheduleStore struct {
	Version int                        `json:"version"`
	Tasks   []professionalScheduleTask `json:"tasks"`
}

type professionalScheduleExecutionResult struct {
	Remote  string
	Address string
	Branch  string
}

type professionalScheduleTimer interface {
	Stop() bool
}

// professionalScheduleAfter is replaced by tests with a capture-only timer.
var professionalScheduleAfter = func(delay time.Duration, fn func()) professionalScheduleTimer {
	return safeAfterFunc(delay, fn)
}

var (
	professionalScheduleManagers sync.Map
	professionalScheduleIDSeq    atomic.Uint64
)

type professionalScheduleActive struct {
	generation uint64
	timer      professionalScheduleTimer
	cancel     context.CancelFunc
	running    bool
}

type professionalScheduleManager struct {
	app         *app
	storeDir    string
	tasks       []professionalScheduleTask
	loadErr     error
	problem     error
	version     uint64
	active      map[string]*professionalScheduleActive
	generations uint64
	observers   map[uint64]func()
	nextSeenID  uint64

	after      func(time.Duration, func()) professionalScheduleTimer
	now        func() time.Time
	runTimeout time.Duration
	execute    func(context.Context, professionalScheduleTask) (professionalScheduleExecutionResult, error)
	post       func(func())
}

func professionalScheduleManagerFor(a *app) *professionalScheduleManager {
	if existing, ok := professionalScheduleManagers.Load(a); ok {
		return existing.(*professionalScheduleManager)
	}
	window := ui.Current()
	candidate := newProfessionalScheduleManager(a, window)
	actual, _ := professionalScheduleManagers.LoadOrStore(a, candidate)
	return actual.(*professionalScheduleManager)
}

func newProfessionalScheduleManager(a *app, window *ui.Context) *professionalScheduleManager {
	storeDir := ""
	if a != nil {
		storeDir = a.dataDir()
	}
	m := &professionalScheduleManager{
		app:        a,
		storeDir:   storeDir,
		active:     map[string]*professionalScheduleActive{},
		observers:  map[uint64]func(){},
		after:      professionalScheduleAfter,
		now:        time.Now,
		runTimeout: professionalScheduleRunTimeout,
	}
	m.execute = func(ctx context.Context, task professionalScheduleTask) (professionalScheduleExecutionResult, error) {
		return executeProfessionalScheduleTask(ctx, task, defaultProfessionalScheduleExecutor())
	}
	m.post = func(fn func()) {
		fn = safeEvent0(fn)
		if a != nil && a.update != nil {
			a.update(fn)
			return
		}
		if window != nil {
			window.Post(fn)
			return
		}
		fn()
	}
	tasks, err := loadProfessionalScheduleTasks(storeDir)
	if err != nil {
		m.loadErr = err
		return m
	}
	m.tasks = tasks
	return m
}

func (m *professionalScheduleManager) observe(fn func()) uint64 {
	m.nextSeenID++
	id := m.nextSeenID
	m.observers[id] = fn
	return id
}

func (m *professionalScheduleManager) unobserve(id uint64) {
	delete(m.observers, id)
}

func (m *professionalScheduleManager) bump() {
	m.version++
	for _, fn := range m.observers {
		if fn != nil {
			fn()
		}
	}
	redraw()
}

func (m *professionalScheduleManager) tasksSnapshot() []professionalScheduleTask {
	return cloneProfessionalScheduleTasks(m.tasks)
}

func (m *professionalScheduleManager) task(id string) (professionalScheduleTask, bool) {
	for _, task := range m.tasks {
		if task.ID == id {
			return task, true
		}
	}
	return professionalScheduleTask{}, false
}

func (m *professionalScheduleManager) ensureWritable() error {
	if m.loadErr != nil {
		m.problem = m.loadErr
		m.bump()
		return m.loadErr
	}
	return nil
}

func (m *professionalScheduleManager) addTask(task professionalScheduleTask) (professionalScheduleTask, error) {
	if err := m.ensureWritable(); err != nil {
		return professionalScheduleTask{}, err
	}
	if len(m.tasks) >= professionalScheduleMaxTasks {
		return professionalScheduleTask{}, errProfessionalScheduleMaxTasks
	}
	normalized, err := normalizeProfessionalScheduleTask(task, true)
	if err != nil {
		return professionalScheduleTask{}, err
	}
	if normalized.ID == "" {
		normalized.ID = newProfessionalScheduleTaskID(m.now(), m.tasks)
	} else if m.hasTask(normalized.ID) {
		return professionalScheduleTask{}, errProfessionalScheduleDamaged
	}
	normalized.Enabled = false
	normalized.Status = professionalScheduleStatusDisabled
	normalized.LastSync = time.Time{}
	normalized.LastError = ""
	next := append(cloneProfessionalScheduleTasks(m.tasks), normalized)
	if err := saveProfessionalScheduleTasks(m.storeDir, next); err != nil {
		m.problem = err
		m.bump()
		return professionalScheduleTask{}, err
	}
	m.tasks = next
	m.problem = nil
	m.bump()
	return normalized, nil
}

func (m *professionalScheduleManager) startTask(id string) error {
	if err := m.ensureWritable(); err != nil {
		return err
	}
	index := m.indexOfTask(id)
	if index < 0 {
		return errProfessionalScheduleMissing
	}
	normalized, err := normalizeProfessionalScheduleTask(m.tasks[index], true)
	if err != nil {
		m.problem = err
		m.bump()
		return err
	}
	if existing := m.active[id]; existing != nil && m.tasks[index].Enabled {
		return nil
	}
	now := m.now()
	next, err := nextProfessionalScheduleTrigger(now, normalized.Triggers)
	if err != nil {
		m.problem = err
		m.bump()
		return err
	}
	normalized.Enabled = true
	normalized.Status = professionalScheduleStatusWaiting
	normalized.LastError = ""
	nextTasks := cloneProfessionalScheduleTasks(m.tasks)
	nextTasks[index] = normalized
	if err := saveProfessionalScheduleTasks(m.storeDir, nextTasks); err != nil {
		m.problem = err
		m.bump()
		return err
	}
	m.cancelActive(id)
	m.tasks = nextTasks
	m.generations++
	active := &professionalScheduleActive{generation: m.generations}
	m.active[id] = active
	m.problem = nil
	m.armTaskTimer(id, active, next.Sub(now))
	m.bump()
	return nil
}

func (m *professionalScheduleManager) stopTask(id string) error {
	if err := m.ensureWritable(); err != nil {
		return err
	}
	index := m.indexOfTask(id)
	if index < 0 {
		return errProfessionalScheduleMissing
	}
	m.cancelActive(id)
	nextTasks := cloneProfessionalScheduleTasks(m.tasks)
	nextTasks[index].Enabled = false
	nextTasks[index].Status = professionalScheduleStatusStopped
	m.tasks = nextTasks
	err := saveProfessionalScheduleTasks(m.storeDir, nextTasks)
	if err != nil {
		m.problem = err
	} else {
		m.problem = nil
	}
	m.bump()
	return err
}

func (m *professionalScheduleManager) deleteTask(id string) error {
	if err := m.ensureWritable(); err != nil {
		return err
	}
	index := m.indexOfTask(id)
	if index < 0 {
		return errProfessionalScheduleMissing
	}
	nextTasks := make([]professionalScheduleTask, 0, len(m.tasks)-1)
	for i, task := range m.tasks {
		if i != index {
			nextTasks = append(nextTasks, cloneProfessionalScheduleTask(task))
		}
	}
	if err := saveProfessionalScheduleTasks(m.storeDir, nextTasks); err != nil {
		m.problem = err
		m.bump()
		return err
	}
	m.cancelActive(id)
	m.tasks = nextTasks
	m.problem = nil
	m.bump()
	return nil
}

func (m *professionalScheduleManager) hasTask(id string) bool {
	return m.indexOfTask(id) >= 0
}

func (m *professionalScheduleManager) indexOfTask(id string) int {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return i
		}
	}
	return -1
}

func (m *professionalScheduleManager) cancelActive(id string) {
	active := m.active[id]
	if active == nil {
		return
	}
	delete(m.active, id)
	if active.timer != nil {
		active.timer.Stop()
		active.timer = nil
	}
	if active.cancel != nil {
		active.cancel()
		active.cancel = nil
	}
	active.running = false
}

func (m *professionalScheduleManager) armTaskTimer(id string, active *professionalScheduleActive, delay time.Duration) {
	if m.after == nil {
		return
	}
	if delay < time.Millisecond {
		delay = time.Millisecond
	}
	generation := active.generation
	timer := m.after(delay, func() {
		m.post(func() { m.fireTask(id, generation) })
	})
	if current := m.active[id]; current == active && current.generation == generation {
		current.timer = timer
	}
}

func (m *professionalScheduleManager) fireTask(id string, generation uint64) {
	active := m.active[id]
	if active == nil || active.generation != generation {
		return
	}
	if active.timer != nil {
		active.timer.Stop()
		active.timer = nil
	}
	index := m.indexOfTask(id)
	if index < 0 || !m.tasks[index].Enabled {
		m.cancelActive(id)
		m.bump()
		return
	}
	task := m.tasks[index]
	if active.running {
		next, err := nextProfessionalScheduleTrigger(m.now(), task.Triggers)
		if err == nil {
			m.armTaskTimer(id, active, next.Sub(m.now()))
		}
		return
	}
	nextTasks := cloneProfessionalScheduleTasks(m.tasks)
	nextTasks[index].Status = professionalScheduleStatusRunning
	nextTasks[index].LastError = ""
	saveErr := saveProfessionalScheduleTasks(m.storeDir, nextTasks)
	m.tasks = nextTasks
	task = nextTasks[index]
	timeout := m.runTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	active.cancel = cancel
	active.running = true
	if saveErr != nil {
		m.problem = saveErr
	} else {
		m.problem = nil
	}
	m.bump()
	go func() {
		result := professionalScheduleExecutionResult{}
		var runErr error
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					reportBackgroundPanic(recovered)
					runErr = errProfessionalScheduleUnexpected
				}
			}()
			if m.execute != nil {
				result, runErr = m.execute(ctx, task)
			} else {
				runErr = errProfessionalScheduleUnexpected
			}
		}()
		m.post(func() { m.finishTask(id, generation, result, runErr) })
	}()
}

func (m *professionalScheduleManager) finishTask(id string, generation uint64,
	result professionalScheduleExecutionResult, runErr error) {
	active := m.active[id]
	if active == nil || active.generation != generation {
		return
	}
	if active.cancel != nil {
		active.cancel()
		active.cancel = nil
	}
	active.running = false
	index := m.indexOfTask(id)
	if index < 0 || !m.tasks[index].Enabled {
		m.cancelActive(id)
		return
	}
	nextTasks := cloneProfessionalScheduleTasks(m.tasks)
	finished := &nextTasks[index]
	if result.Remote != "" && validProfessionalScheduleRemote(result.Remote) {
		finished.Remote = result.Remote
	}
	if result.Branch != "" && validProfessionalScheduleBranch(result.Branch) {
		finished.Branch = result.Branch
	}
	if result.Address != "" {
		finished.Address = professionalScheduleSafeDetail(result.Address)
	}
	if runErr != nil {
		finished.Status = professionalScheduleStatusFailed
		finished.LastError = professionalScheduleErrorText(runErr)
	} else {
		finished.Status = professionalScheduleStatusSucceeded
		finished.LastError = ""
		finished.LastSync = m.now()
	}
	saveErr := saveProfessionalScheduleTasks(m.storeDir, nextTasks)
	if saveErr != nil {
		m.problem = saveErr
	} else {
		m.problem = nil
	}
	m.tasks = nextTasks
	m.bump()
	if current := m.active[id]; current == active && current.generation == generation && finished.Enabled {
		next, err := nextProfessionalScheduleTrigger(m.now(), finished.Triggers)
		if err == nil {
			m.armTaskTimer(id, current, next.Sub(m.now()))
		}
	}
}

func newProfessionalScheduleTaskID(now time.Time, tasks []professionalScheduleTask) string {
	if now.IsZero() {
		now = time.Now()
	}
	seen := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		seen[task.ID] = true
	}
	for {
		sequence := professionalScheduleIDSeq.Add(1)
		id := fmt.Sprintf("task-%d-%d", now.UnixNano(), sequence)
		if !seen[id] {
			return id
		}
	}
}

func normalizeProfessionalScheduleTask(task professionalScheduleTask, requireRepository bool) (professionalScheduleTask, error) {
	task.ID = strings.TrimSpace(task.ID)
	switch task.Kind {
	case professionalScheduleKindUpdate:
	case professionalScheduleKindBranchLock:
		return professionalScheduleTask{}, errProfessionalScheduleBranchLock
	default:
		return professionalScheduleTask{}, errProfessionalScheduleBranchLock
	}
	name, err := normalizeProfessionalScheduleName(task.Name)
	if err != nil {
		return professionalScheduleTask{}, err
	}
	repositoryPath, err := normalizeProfessionalScheduleLocalRepository(task.Repository, requireRepository)
	if err != nil {
		return professionalScheduleTask{}, err
	}
	triggers, err := parseProfessionalScheduleTriggers(strings.Join(task.Triggers, ";"))
	if err != nil {
		return professionalScheduleTask{}, err
	}
	switch task.Strategy {
	case professionalScheduleStrategySyncOnly, professionalScheduleStrategyNormal:
	case professionalScheduleStrategyAutoStash, professionalScheduleStrategyForce:
		return professionalScheduleTask{}, errProfessionalScheduleStrategy
	default:
		return professionalScheduleTask{}, errProfessionalScheduleStrategy
	}
	task.Name = name
	task.Repository = repositoryPath
	task.Triggers = triggers
	task.Remote = strings.TrimSpace(task.Remote)
	if task.Remote != "" && !validProfessionalScheduleRemote(task.Remote) {
		task.Remote = ""
	}
	task.Branch = strings.TrimSpace(task.Branch)
	if task.Branch != "" && !validProfessionalScheduleBranch(task.Branch) {
		task.Branch = ""
	}
	task.Address = professionalScheduleSafeDetail(task.Address)
	task.LastError = professionalScheduleSafeDetail(task.LastError)
	if task.Status == "" {
		task.Status = professionalScheduleStatusDisabled
	}
	return task, nil
}

func normalizeProfessionalScheduleName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > professionalScheduleMaxNameRunes {
		return "", errProfessionalScheduleName
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", errProfessionalScheduleName
		}
	}
	return value, nil
}

func normalizeProfessionalScheduleLocalRepository(raw string, requireExists bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > professionalScheduleMaxPathBytes ||
		strings.IndexFunc(raw, func(r rune) bool { return unicode.IsControl(r) }) >= 0 {
		return "", errProfessionalScheduleRepository
	}
	raw = expandHome(raw)
	if strings.Contains(raw, "://") {
		return "", errProfessionalScheduleRepository
	}
	location, err := workspace.Parse(raw)
	if err != nil || location.IsRemote() {
		return "", errProfessionalScheduleRepository
	}
	raw = filepath.Clean(raw)
	if !filepath.IsAbs(raw) {
		return "", errProfessionalScheduleRepository
	}
	if requireExists {
		info, err := os.Stat(raw)
		if err != nil || !info.IsDir() {
			return "", errProfessionalScheduleRepository
		}
	}
	return raw, nil
}

func parseProfessionalScheduleTriggers(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errProfessionalScheduleTriggersEmpty
	}
	raw = strings.ReplaceAll(raw, "；", ";")
	parts := strings.Split(raw, ";")
	if len(parts) > professionalScheduleMaxTriggers {
		return nil, errProfessionalScheduleTriggerCount
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errProfessionalScheduleTriggerFormat
		}
		hourText, minuteText, ok := strings.Cut(part, ":")
		if !ok || hourText == "" || len(hourText) > 2 || len(minuteText) != 2 ||
			strings.Contains(minuteText, ":") {
			return nil, errProfessionalScheduleTriggerFormat
		}
		for _, text := range []string{hourText, minuteText} {
			for i := 0; i < len(text); i++ {
				if text[i] < '0' || text[i] > '9' {
					return nil, errProfessionalScheduleTriggerFormat
				}
			}
		}
		hour, _ := strconv.Atoi(hourText)
		minute, _ := strconv.Atoi(minuteText)
		if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
			return nil, errProfessionalScheduleTriggerRange
		}
		canonical := fmt.Sprintf("%02d:%02d", hour, minute)
		if !seen[canonical] {
			seen[canonical] = true
			out = append(out, canonical)
		}
	}
	if len(out) > professionalScheduleMaxTriggers {
		return nil, errProfessionalScheduleTriggerCount
	}
	sort.Strings(out)
	return out, nil
}

func professionalScheduleClockParts(trigger string) (int, int, bool) {
	hourText, minuteText, ok := strings.Cut(trigger, ":")
	if !ok || hourText == "" || len(minuteText) != 2 {
		return 0, 0, false
	}
	hour, err := strconv.Atoi(hourText)
	if err != nil {
		return 0, 0, false
	}
	minute, err := strconv.Atoi(minuteText)
	if err != nil {
		return 0, 0, false
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, 0, false
	}
	return hour, minute, true
}

func nextProfessionalScheduleTrigger(now time.Time, triggers []string) (time.Time, error) {
	parsed, err := parseProfessionalScheduleTriggers(strings.Join(triggers, ";"))
	if err != nil {
		return time.Time{}, err
	}
	location := now.Location()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	for _, trigger := range parsed {
		hour, minute, ok := professionalScheduleClockParts(trigger)
		if !ok {
			return time.Time{}, errProfessionalScheduleTriggerFormat
		}
		candidate := midnight.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
		if candidate.After(now) {
			return candidate, nil
		}
	}
	hour, minute, _ := professionalScheduleClockParts(parsed[0])
	return midnight.AddDate(0, 0, 1).Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute), nil
}

func validProfessionalScheduleRemote(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		alnum := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if alnum || c == '.' || c == '_' || c == '-' {
			if i == 0 && (c == '-' || c == '.') {
				return false
			}
			continue
		}
		return false
	}
	return true
}

func validProfessionalScheduleBranch(name string) bool {
	if name == "" || len(name) > 255 || strings.HasPrefix(name, "-") ||
		strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") ||
		strings.HasSuffix(name, ".") || strings.HasSuffix(name, ".lock") ||
		strings.Contains(name, "..") || strings.Contains(name, "@{") ||
		strings.Contains(name, "//") || strings.Contains(name, "\\") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
		switch r {
		case '~', '^', ':', '?', '*', '[':
			return false
		}
	}
	return true
}

func cloneProfessionalScheduleTask(task professionalScheduleTask) professionalScheduleTask {
	task.Triggers = append([]string(nil), task.Triggers...)
	return task
}

func cloneProfessionalScheduleTasks(tasks []professionalScheduleTask) []professionalScheduleTask {
	if len(tasks) == 0 {
		return nil
	}
	out := make([]professionalScheduleTask, len(tasks))
	for i, task := range tasks {
		out[i] = cloneProfessionalScheduleTask(task)
	}
	return out
}

func professionalScheduleStorePath(dataDir string) string {
	dataDir = strings.TrimSpace(dataDir)
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, professionalScheduleStoreName)
}

func loadProfessionalScheduleTasks(dataDir string) ([]professionalScheduleTask, error) {
	path := professionalScheduleStorePath(dataDir)
	if path == "" {
		return nil, errProfessionalScheduleStorage
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errProfessionalScheduleLoad, err)
	}
	if len(data) == 0 || len(data) > professionalScheduleStoreLimit {
		return nil, errProfessionalScheduleDamaged
	}
	var store professionalScheduleStore
	if err := json.Unmarshal(data, &store); err != nil || store.Version != professionalScheduleStoreVersion ||
		len(store.Tasks) > professionalScheduleMaxTasks {
		return nil, errProfessionalScheduleDamaged
	}
	seen := map[string]bool{}
	out := make([]professionalScheduleTask, 0, len(store.Tasks))
	for _, stored := range store.Tasks {
		if stored.ID == "" || seen[stored.ID] {
			return nil, errProfessionalScheduleDamaged
		}
		seen[stored.ID] = true
		normalized, err := normalizeProfessionalScheduleTask(stored, false)
		if err != nil {
			return nil, errProfessionalScheduleDamaged
		}
		normalized.Enabled = false
		normalized.Status = professionalScheduleStatusDisabled
		normalized.LastError = professionalScheduleSafeDetail(normalized.LastError)
		out = append(out, normalized)
	}
	return out, nil
}

func saveProfessionalScheduleTasks(dataDir string, tasks []professionalScheduleTask) error {
	path := professionalScheduleStorePath(dataDir)
	if path == "" {
		return errProfessionalScheduleStorage
	}
	if len(tasks) > professionalScheduleMaxTasks {
		return errProfessionalScheduleMaxTasks
	}
	store := professionalScheduleStore{
		Version: professionalScheduleStoreVersion,
		Tasks:   cloneProfessionalScheduleTasks(tasks),
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	if len(data) > professionalScheduleStoreLimit {
		return fmt.Errorf("%w: data is too large", errProfessionalScheduleSave)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	file, err := os.CreateTemp(dir, ".scheduled-tasks-*")
	if err != nil {
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	if written, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	} else if written != len(data) {
		_ = file.Close()
		return fmt.Errorf("%w: incomplete write", errProfessionalScheduleSave)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("%w: %v", errProfessionalScheduleSave, err)
	}
	return nil
}

func professionalScheduleSafeDetail(text string) string {
	text = repository.RedactSecrets(text)
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}
	const limit = 360
	runes := []rune(text)
	if len(runes) > limit {
		text = string(runes[:limit]) + "…"
	}
	return text
}
