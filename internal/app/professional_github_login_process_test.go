package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// This executable is local to the test and never invokes the real gh or a
// browser. Its separate streams match gh's empty-config status behavior.
func TestProfessionalGitHubCLIExecutableSeparatesOutputStreams(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake executable uses a POSIX shell")
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "gh")
	const script = `#!/bin/sh
printf '%s\n' "$*" >> "$GH_FAKE_CALLS"
case "$*" in
  'auth status --hostname github.com --json hosts')
    printf '%s\n' '{"hosts":{}}'
    printf '%s\n' 'You are not logged into any GitHub hosts' >&2
    ;;
  'auth login --hostname github.com --web --skip-ssh-key')
    printf '%s\n' 'one-time code: BAD1-BAD2'
    printf '%s\n' 'First copy your one-time code: AB12-CD34' >&2
    ;;
  'api --hostname github.com user')
    if [ "$GH_FAKE_REJECT" = 1 ]; then
      printf '%s\n' '{"message":"Bad credentials"}'
      printf '%s\n' 'secret API diagnostic' >&2
      exit 1
    fi
    printf '%s\n' '{"login":"test-user"}'
    printf '%s\n' 'API warning on stderr' >&2
    ;;
  *) exit 91 ;;
esac
`
	if err := os.WriteFile(program, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	callsFile := filepath.Join(dir, "calls")
	t.Setenv("GH_FAKE_CALLS", callsFile)
	t.Setenv("GH_FAKE_REJECT", "0")
	cli := professionalGitHubCLI{resolve: func() (string, error) { return program, nil }}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var codes []string
	if err := cli.Login(ctx, func(code string) { codes = append(codes, code) }); err != nil {
		t.Fatalf("fake gh login: %v", err)
	}
	if !reflect.DeepEqual(codes, []string{"AB12-CD34"}) {
		t.Fatalf("device codes = %q, want stderr code only", codes)
	}
	data, err := os.ReadFile(callsFile)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"auth status --hostname github.com --json hosts",
		"auth login --hostname github.com --web --skip-ssh-key",
		"api --hostname github.com user",
	}
	if calls := strings.Split(strings.TrimSpace(string(data)), "\n"); !reflect.DeepEqual(calls, want) {
		t.Fatalf("fake gh calls = %q", calls)
	}
	t.Setenv("GH_FAKE_REJECT", "1")
	err = cli.Login(ctx, func(string) {})
	if err == nil || strings.Contains(err.Error(), "secret API diagnostic") {
		t.Fatalf("API failure should be reported without stderr: %v", err)
	}
}
