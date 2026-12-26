package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/executil"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// professionalGitHubCLI uses gh's own configuration and credential storage.
// It never sends CLI diagnostics or credentials to the UI.
type professionalGitHubCLI struct {
	resolve func() (string, error)
	run     func(context.Context, string, []string, io.Writer, io.Writer) error
}

var professionalGitHubCodePattern = regexp.MustCompile(`(?i)one-time code:\s*([A-Z0-9]{4}-[A-Z0-9]{4})\b`)
var professionalGitHubDeviceCodePattern = regexp.MustCompile(`^[A-Z0-9]{4}-[A-Z0-9]{4}$`)
var professionalGitHubUsernamePattern = regexp.MustCompile(`^([A-Za-z0-9]|[A-Za-z0-9][A-Za-z0-9-]{0,37}[A-Za-z0-9])$`)

type professionalGitHubCodeWriter struct {
	mu     sync.Mutex
	buffer string
	sent   bool
	report func(string)
}

func (w *professionalGitHubCodeWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.sent {
		w.buffer += string(p)
		if len(w.buffer) > 4096 {
			w.buffer = w.buffer[len(w.buffer)-4096:]
		}
		if match := professionalGitHubCodePattern.FindStringSubmatch(w.buffer); match != nil {
			w.sent = true
			w.buffer = ""
			w.report(strings.ToUpper(match[1]))
		}
	}
	return len(p), nil
}

func (w *professionalGitHubCodeWriter) clear() {
	w.mu.Lock()
	w.buffer = ""
	w.mu.Unlock()
}

func professionalGitHubCommand(ctx context.Context, program string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, program, args...)
	// gh is non-interactive. The component opens the fixed device URL when gh
	// emits a code. Do not allow gh to launch a configured browser command.
	// Git configuration writes, if attempted by gh, cannot reach the user's
	// global or system Git configuration.
	// Match the explicit github.com CLI identity used by the repository list.
	// An inherited token would otherwise verify a different user than gh saved.
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "GH_HOST", "GH_REPO":
			continue
		}
		command.Env = append(command.Env, entry)
	}
	command.Env = append(command.Env, "GH_HOST=github.com", "LC_ALL=C", "NO_COLOR=1", "GH_FORCE_TTY=", "GH_PROMPT_DISABLED=1",
		"GH_BROWSER="+os.DevNull, "BROWSER="+os.DevNull, "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	command.WaitDelay = 2 * time.Second
	return command
}

// A host with any existing account is never passed to auth login. An active,
// valid account can be used immediately; an invalid account is left untouched.
func (cli professionalGitHubCLI) Login(ctx context.Context, report func(string)) error {
	resolve := cli.resolve
	if resolve == nil {
		resolve = func() (string, error) { return repository.ResolveHostingProgram("gh") }
	}
	run := cli.run
	if run == nil {
		run = func(ctx context.Context, program string, args []string, stdout, stderr io.Writer) error {
			command := professionalGitHubCommand(ctx, program, args...)
			command.Stdout, command.Stderr = stdout, stderr
			return command.Run()
		}
	}
	program, err := resolve()
	if err != nil {
		return err
	}
	verifyAccount := func() error {
		result := &executil.BoundedOutput{Limit: 64 * 1024}
		diagnostics := &executil.BoundedOutput{Limit: 32 * 1024}
		err := run(ctx, program, []string{"api", "--hostname", "github.com", "user"}, result, diagnostics)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return errors.New("github account verification failed")
		}
		var account struct {
			Login   string `json:"login"`
			Message string `json:"message"`
		}
		if json.Unmarshal([]byte(result.String()), &account) != nil || account.Message != "" || !professionalGitHubUsernamePattern.MatchString(account.Login) {
			return errors.New("github account verification failed")
		}
		return nil
	}
	output := &executil.BoundedOutput{Limit: 64 * 1024}
	diagnostics := &executil.BoundedOutput{Limit: 32 * 1024}
	err = run(ctx, program, []string{"auth", "status", "--hostname", "github.com", "--json", "hosts"}, output, diagnostics)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	known := false
	if err != nil {
		// Only gh's explicit no-account result permits a new login. Network,
		// configuration and unsupported-version errors fail closed.
		if !strings.Contains(strings.ToLower(diagnostics.String()), "not logged into any github hosts") {
			return errors.New("github authentication status unavailable")
		}
	} else {
		var state struct {
			Hosts map[string]json.RawMessage `json:"hosts"`
		}
		if json.Unmarshal([]byte(output.String()), &state) != nil || state.Hosts == nil {
			return errors.New("github authentication status unavailable")
		}
		if accounts, ok := state.Hosts["github.com"]; ok {
			var entries []json.RawMessage
			if json.Unmarshal(accounts, &entries) != nil || entries == nil {
				return errors.New("github authentication status unavailable")
			}
			known = len(entries) > 0
		} else if len(state.Hosts) != 0 {
			// A response for another host cannot establish github.com is signed out.
			return errors.New("github authentication status unavailable")
		}
	}
	if known {
		if err := run(ctx, program, []string{"auth", "status", "--active", "--hostname", "github.com"}, io.Discard, &executil.BoundedOutput{Limit: 32 * 1024}); err != nil {
			return errors.New("existing github authentication is not usable")
		}
		return verifyAccount()
	}
	writer := &professionalGitHubCodeWriter{report: report}
	err = run(ctx, program, []string{"auth", "login", "--hostname", "github.com", "--web", "--skip-ssh-key"}, io.Discard, writer)
	writer.clear()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("github authentication failed")
	}
	return verifyAccount()
}
