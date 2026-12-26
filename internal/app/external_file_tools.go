package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// Rules are application preferences. Neither Git config nor editor commands
// supply executables, switches, environment variables or file names.
type fileToolRule struct {
	Merge     bool   `json:"merge,omitempty"`
	Extension string `json:"extension"`
	Program   string `json:"program"`
	Arguments string `json:"arguments"`
	Digest    string `json:"digest"`
}

func fileToolExtension(s string) string {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(s) == 0 || len(s) > 32 {
		return ""
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("_+-", r)) {
			return ""
		}
	}
	return "." + s
}

func fileToolDefaultArguments(merge bool) string {
	if merge {
		return "{base} {left} {right} -o {output}"
	}
	return "{left} {right}"
}

// Split before substitution. Only known literal switches and standalone
// positions are allowed, so a file name cannot introduce another argument.
func (r fileToolRule) arguments(dir string) ([]string, bool) {
	if len(r.Arguments) > 256 || strings.ContainsAny(r.Arguments, "\r\n\x00") {
		return nil, false
	}
	args, err := splitEditorCommand(r.Arguments)
	if err != nil || len(args) > 12 {
		return nil, false
	}
	required := map[string]string{"{left}": "left", "{right}": "right"}
	if r.Merge {
		required["{base}"] = "base"
		required["{output}"] = "output"
	}
	for i, arg := range args {
		if name, ok := required[arg]; ok {
			args[i] = filepath.Join(dir, name+r.Extension)
			delete(required, arg)
			continue
		}
		switch arg {
		case "--wait", "--diff", "--merge", "--output", "-o", "-d", "-m", "-w", "--readonly":
		default:
			return nil, false
		}
	}
	return args, len(required) == 0
}

func localFileToolPath(path string) bool {
	return filepath.IsAbs(path) && filepath.Clean(path) == path &&
		!strings.HasPrefix(path, `\\`) && !strings.HasPrefix(path, "//") &&
		!strings.ContainsAny(path, "\r\n\x00") && utf8.ValidString(path)
}

func (r fileToolRule) valid() bool {
	if r.Extension == "" || fileToolExtension(r.Extension) != r.Extension || !localFileToolPath(r.Program) || len(r.Digest) != sha256.Size*2 {
		return false
	}
	if _, err := hex.DecodeString(r.Digest); err != nil {
		return false
	}
	_, ok := r.arguments("")
	return ok
}

func matchFileTool(rules []fileToolRule, path string, merge bool) (fileToolRule, bool) {
	suffix := strings.ToLower(filepath.Ext(path))
	var found fileToolRule
	for _, rule := range rules {
		if rule.Merge == merge && rule.Extension == suffix {
			if found.Program != "" || !rule.valid() {
				return fileToolRule{}, false
			}
			found = rule
		}
	}
	return found, found.Program != ""
}

// Resolve links at selection and again at launch. Refuse a program under a
// checkout even if a symlink outside the checkout points to it.
func inspectFileTool(path string) (string, string, error) {
	if !localFileToolPath(path) {
		return "", "", os.ErrInvalid
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil || !localFileToolPath(path) {
		return "", "", os.ErrInvalid
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if strings.EqualFold(filepath.Base(dir), ".git") {
			return "", "", os.ErrInvalid
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, os.ErrNotExist) {
			return "", "", os.ErrInvalid
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(path)), ".exe")
	switch strings.TrimRight(name, "0123456789.") {
	case "sh", "bash", "zsh", "dash", "fish", "ksh", "csh", "tcsh", "cmd", "powershell", "pwsh", "env", "open", "start", "osascript", "wscript", "cscript", "git", "sudo", "xargs", "busybox", "wsl", "rundll32", "rundll", "mshta",
		"python", "pythonw", "node", "bun", "deno", "ruby", "perl", "php", "java", "js", "lua", "tclsh", "make", "awk", "gawk", "dotnet", "swift", "bashenv", "nu", "wslhost":
		return "", "", os.ErrInvalid
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 512<<20 ||
		runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 ||
		runtime.GOOS == "windows" && !strings.EqualFold(filepath.Ext(path), ".exe") {
		return "", "", os.ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return "", "", os.ErrInvalid
	}
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return "", "", err
	}
	// Native executables only, including universal Mach-O. No script handlers.
	switch runtime.GOOS {
	case "windows":
		if string(magic[:2]) != "MZ" {
			return "", "", os.ErrInvalid
		}
	case "darwin":
		switch string(magic[:]) {
		case "\xcf\xfa\xed\xfe", "\xfe\xed\xfa\xcf", "\xca\xfe\xba\xbe", "\xca\xfe\xba\xbf":
		default:
			return "", "", os.ErrInvalid
		}
	default:
		if string(magic[:]) != "\x7fELF" {
			return "", "", os.ErrInvalid
		}
	}
	h := sha256.New()
	h.Write(magic[:])
	n, err := io.Copy(h, io.LimitReader(f, 512<<20))
	after, statErr := os.Lstat(path)
	if err != nil || statErr != nil || !os.SameFile(info, after) || n+4 != info.Size() || !info.ModTime().Equal(after.ModTime()) {
		return "", "", os.ErrInvalid
	}
	return path, hex.EncodeToString(h.Sum(nil)), nil
}

// Capture only the snapshot that is already on screen in the source tab.
// Partial hunks, filter output and missing stages cannot stand in for files.
type fileToolSnapshot struct {
	path, root, left, right, base string
	merge                         bool
}

func (a *app) fileToolSelection() (fileToolSnapshot, bool) {
	if a.settingsTab == nil || a.settingsTab.contextOrigin == nil {
		return fileToolSnapshot{}, false
	}
	source := a.settingsTab.contextOrigin.app
	if source == nil || source.location.IsRemote() || source.jjMode() || source.workspaceTab != sectionChanges ||
		source.snapshot.Root == "" || source.snapshot.Root != a.snapshot.Root || source.actionBusy || source.diffLoading || source.diffError != "" {
		return fileToolSnapshot{}, false
	}
	change, ok := source.selectedChange()
	if !ok || change.file.Resolved || change.file.JJConflict {
		return fileToolSnapshot{}, false
	}
	s := fileToolSnapshot{root: source.snapshot.Root, path: change.file.Path, merge: change.file.HasMergeConflicts}
	if s.merge {
		stages := source.conflictStages
		if source.diffKey != "conflict\x00"+s.path || !stages.Base.Present || !stages.Current.Present || !stages.Incoming.Present {
			return fileToolSnapshot{}, false
		}
		s.base, s.left, s.right = stages.Base.Content, stages.Current.Content, stages.Incoming.Content
	} else {
		if source.diffKey != s.path+"\x00"+change.sideKey() || source.diffState == nil || source.diffOptions.IgnoreWhitespace || source.diffState.Editable {
			return fileToolSnapshot{}, false
		}
		whole := source.diffWhole
		if whole == "" && source.diffWholeFile {
			whole = source.diffPatch
		}
		s.left, s.right, _, _, ok = professionalDiffFullTexts(whole, true)
		if !ok {
			return fileToolSnapshot{}, false
		}
	}
	return s, s.valid()
}

func (s fileToolSnapshot) valid() bool {
	if !localFileToolPath(s.root) || !filepath.IsLocal(s.path) || strings.ContainsAny(s.path, "\r\n\x00") {
		return false
	}
	for _, text := range []string{s.left, s.right, s.base} {
		if len(text) > professionalDiffMetadataLimit || !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
			return false
		}
	}
	return true
}

// A tool must stay alive until its window closes. Originals and the index
// are never handed to it. The merge result is returned separately for export.
func runFileTool(ctx context.Context, r fileToolRule, s fileToolSnapshot, run func(*exec.Cmd) error) (string, error) {
	if !s.valid() || !r.valid() || s.merge != r.Merge || !strings.EqualFold(filepath.Ext(s.path), r.Extension) {
		return "", os.ErrInvalid
	}
	root, err := filepath.EvalSymlinks(s.root)
	if err != nil || fileToolInside(root, r.Program) {
		return "", os.ErrInvalid
	}
	dir, err := os.MkdirTemp("", "ugitgo-tools-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || !localFileToolPath(resolved) || fileToolInside(root, resolved) {
		return "", os.ErrInvalid
	}
	inputs := map[string]string{"left": s.left, "right": s.right}
	if s.merge {
		inputs["base"] = s.base
	}
	for name, text := range inputs {
		if err := os.WriteFile(filepath.Join(dir, name+r.Extension), []byte(text), 0600); err != nil {
			return "", err
		}
	}
	args, ok := r.arguments(dir)
	if !ok {
		return "", os.ErrInvalid
	}
	program, digest, err := inspectFileTool(r.Program)
	if err != nil || program != r.Program || digest != r.Digest {
		return "", os.ErrInvalid
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	cmd.Env = []string{}
	for _, variable := range []string{"HOME", "USER", "LANG", "DISPLAY", "WAYLAND_DISPLAY", "XDG_RUNTIME_DIR", "SYSTEMROOT", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "TMPDIR", "TEMP", "TMP"} {
		if value, ok := os.LookupEnv(variable); ok {
			cmd.Env = append(cmd.Env, variable+"="+value)
		}
	}
	repository.ConfigureBackgroundCommand(cmd)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := run(cmd); err != nil {
		return "", err
	}
	if !s.merge {
		return "", nil
	}
	text, ok := professionalDiffReadWorking(dir, "output"+r.Extension)
	if !ok || !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return "", os.ErrInvalid
	}
	return text, nil
}

func fileToolInside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}

func updatedFileTools(current []fileToolRule, index int, rule fileToolRule) ([]fileToolRule, bool) {
	if !rule.valid() || index < -1 || index >= len(current) {
		return current, false
	}
	for i, existing := range current {
		if i != index && existing.Merge == rule.Merge && strings.EqualFold(existing.Extension, rule.Extension) {
			return current, false
		}
	}
	next := slices.Clone(current)
	if index < 0 {
		next = append(next, rule)
	} else {
		next[index] = rule
	}
	return next, true
}
