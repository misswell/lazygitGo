package app

import (
	"context"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestProfessionalGitHubCLIAuthentication(t *testing.T) {
	for _, tc := range []struct {
		name, status, apiOutput                string
		statusErr, activeErr, loginErr, apiErr error
		wantLogin, wantErr                     bool
	}{
		{name: "new account", status: `{"hosts":{}}`, wantLogin: true},
		{name: "explicitly signed out", status: "You are not logged into any GitHub hosts", statusErr: errors.New("not signed in"), wantLogin: true},
		{name: "existing valid account", status: `{"hosts":{"github.com":[{"active":true}]}}`},
		{name: "existing invalid account", status: `{"hosts":{"github.com":[{"active":true}]}}`, activeErr: errors.New("expired"), wantErr: true},
		{name: "unavailable status", statusErr: errors.New("failed"), wantErr: true},
		{name: "malformed status", status: "not JSON", wantErr: true},
		{name: "null account list", status: `{"hosts":{"github.com":null}}`, wantErr: true},
		{name: "wrong host", status: `{"hosts":{"enterprise.example":[{"active":true}]}}`, wantErr: true},
		{name: "login failure", status: `{"hosts":{}}`, loginErr: errors.New("secret CLI output"), wantLogin: true, wantErr: true},
		{name: "API HTTP error after login", status: `{"hosts":{}}`, apiErr: errors.New("HTTP 401"), wantLogin: true, wantErr: true},
		{name: "API error object after login", status: `{"hosts":{}}`, apiOutput: `{"message":"Bad credentials"}`, wantLogin: true, wantErr: true},
		{name: "API error with a login field", status: `{"hosts":{}}`, apiOutput: `{"login":"valid-name","message":"API rate limit exceeded"}`, wantLogin: true, wantErr: true},
		{name: "API error for existing account", status: `{"hosts":{"github.com":[{"active":true}]}}`, apiErr: errors.New("HTTP 403"), wantErr: true},
		{name: "malformed API response", status: `{"hosts":{}}`, apiOutput: "not JSON", wantLogin: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls [][]string
			cli := professionalGitHubCLI{
				resolve: func() (string, error) { return "/configured/gh", nil },
				run: func(_ context.Context, program string, args []string, stdout, stderr io.Writer) error {
					if program != "/configured/gh" {
						t.Fatalf("program = %q", program)
					}
					calls = append(calls, append([]string(nil), args...))
					if args[0] == "api" {
						if !reflect.DeepEqual(args, []string{"api", "--hostname", "github.com", "user"}) {
							t.Fatalf("unexpected account check = %v", args)
						}
						body := tc.apiOutput
						if body == "" {
							body = `{"login":"test-user"}`
						}
						_, _ = io.WriteString(stdout, body)
						return tc.apiErr
					}
					if len(calls) == 1 {
						if tc.statusErr != nil {
							_, _ = io.WriteString(stderr, tc.status)
						} else {
							_, _ = io.WriteString(stdout, tc.status)
						}
						return tc.statusErr
					}
					if args[1] == "status" {
						return tc.activeErr
					}
					_, _ = io.WriteString(stderr, "First copy your one-time code: AB12-CD34\nsecret terminal output")
					return tc.loginErr
				},
			}
			var code string
			err := cli.Login(context.Background(), func(value string) { code = value })
			if (err != nil) != tc.wantErr {
				t.Fatalf("Login error = %v", err)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Fatal("terminal output leaked through error")
			}
			login := []string{"auth", "login", "--hostname", "github.com", "--web", "--skip-ssh-key"}
			found := false
			for _, args := range calls {
				if reflect.DeepEqual(args, login) {
					found = true
				}
			}
			if found != tc.wantLogin {
				t.Fatalf("login calls = %v", calls)
			}
			if tc.wantLogin && code != "AB12-CD34" {
				t.Fatalf("device code = %q", code)
			}
			if !tc.wantLogin && code != "" {
				t.Fatalf("unexpected code = %q", code)
			}
		})
	}
}

func TestProfessionalGitHubCommandKeepsGitConfigurationIsolated(t *testing.T) {
	for _, key := range []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "GH_HOST", "GH_REPO"} {
		t.Setenv(key, "inherited-override")
	}
	command := professionalGitHubCommand(context.Background(), "/configured/gh", "auth", "login", "--hostname", "github.com", "--web", "--skip-ssh-key")
	for _, entry := range command.Env {
		if strings.HasSuffix(entry, "=inherited-override") {
			t.Fatal("inherited GitHub override reached the login command")
		}
	}
	for _, want := range []string{"GH_HOST=github.com", "GH_PROMPT_DISABLED=1", "GH_BROWSER=" + os.DevNull, "BROWSER=" + os.DevNull, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_SYSTEM=" + os.DevNull} {
		found := false
		for _, entry := range command.Env {
			if entry == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing environment setting %q", want)
		}
	}
	for _, arg := range command.Args {
		if arg == "--git-protocol" || arg == "--insecure-storage" || arg == "--scopes" || arg == "setup-git" {
			t.Errorf("unexpected argument %q", arg)
		}
	}
}

func TestProfessionalGitHubCLIStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cli := professionalGitHubCLI{
		resolve: func() (string, error) { return "gh", nil },
		run:     func(ctx context.Context, _ string, _ []string, _, _ io.Writer) error { cancel(); return ctx.Err() },
	}
	if err := cli.Login(ctx, func(string) { t.Fatal("unexpected device code") }); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %v", err)
	}
}

func TestProfessionalGitHubCLICancellationDuringAccountVerification(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cli := professionalGitHubCLI{
		resolve: func() (string, error) { return "gh", nil },
		run: func(_ context.Context, _ string, args []string, stdout, _ io.Writer) error {
			switch args[0] {
			case "auth":
				if args[1] == "status" {
					_, _ = io.WriteString(stdout, `{"hosts":{}}`)
				}
			case "api":
				cancel()
				_, _ = io.WriteString(stdout, `{"login":"valid-user"}`)
			}
			return nil
		},
	}
	if err := cli.Login(ctx, func(string) {}); !errors.Is(err, context.Canceled) {
		t.Fatalf("verification cancellation = %v", err)
	}
}

func TestProfessionalGitHubDeviceCodeStreaming(t *testing.T) {
	var codes []string
	w := &professionalGitHubCodeWriter{report: func(code string) { codes = append(codes, code) }}
	_, _ = w.Write([]byte("unrelated private output\nFirst copy your one-time co"))
	_, _ = w.Write([]byte("de: ab12-cd34\nother output"))
	_, _ = w.Write([]byte("one-time code: ABCD-1234"))
	if !reflect.DeepEqual(codes, []string{"AB12-CD34"}) {
		t.Fatalf("codes = %v", codes)
	}
	if w.buffer != "" {
		t.Fatal("terminal output remained buffered after receiving the code")
	}
}
