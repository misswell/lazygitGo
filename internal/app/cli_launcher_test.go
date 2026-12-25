package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The Windows installer makes ugitgo available on PATH without changing the
// previous application's files or shortcuts.
// Keep the packager hook, its install/uninstall halves, and the environment
// notification together: a missing half leaves either no command or a stale
// PATH entry.
func TestWindowsCommandLineLauncherPackaging(t *testing.T) {
	_, source, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(source), "..", "..")
	data, err := os.ReadFile(filepath.Join(root, "mygo.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Windows struct {
			InstallerInclude string `json:"installerInclude"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if config.Windows.InstallerInclude == "" {
		t.Fatal("the Windows package does not install ugitgo on PATH")
	}
	include, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(config.Windows.InstallerInclude)))
	if err != nil {
		t.Fatal(err)
	}
	script := string(include)
	for _, want := range []string{
		"!macro customInstall",
		"!macro customUnInstall",
		"UGITGO_INSTALL_DIR",
		"lazygitgo-path.ps1",
		"WM_SETTINGCHANGE",
		"runUgitgoPathScript",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the Windows installer hook lacks %q", want)
		}
	}
	for _, forbidden := range []string{
		"LAZYGITGO_INSTALL_DIR",
		"Delete ",
		"FileOpen ",
		"CreateDesktopShortcut",
		"lazygitGo.cmd",
		"lazygitGo.lnk",
		"lazygitGo.exe",
	} {
		if strings.Contains(script, forbidden) {
			t.Errorf("the Windows installer hook still changes legacy files with %q", forbidden)
		}
	}
	helper, err := os.ReadFile(filepath.Join(root, "resources", "windows", "lazygitgo-path.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ValidateSet('Add', 'Remove')", "UGITGO_INSTALL_DIR", "SetEnvironmentVariable('Path'"} {
		if !strings.Contains(string(helper), want) {
			t.Errorf("the Windows PATH helper lacks %q", want)
		}
	}
	if strings.Contains(string(helper), "LAZYGITGO_INSTALL_DIR") {
		t.Error("the Windows PATH helper still reads the legacy install directory")
	}
}

// Exercise the distributed launcher with a recorder standing in for macOS
// LaunchServices, so CI verifies argument delivery without opening a GUI.
func TestMacOSCommandLineLauncher(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the macOS launcher is a POSIX shell script")
	}
	_, source, _, _ := runtime.Caller(0)
	launcher := filepath.Join(filepath.Dir(source), "..", "..", "resources", "darwin", "lazygitgo")
	root := t.TempDir()
	app := filepath.Join(root, "ugitgo.app")
	if err := os.Mkdir(app, 0o755); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(root, "repo's $(touch UNEXPECTED) folder")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "open-arguments")
	open := filepath.Join(root, "open")
	if err := os.WriteFile(open, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$UGITGO_LAUNCHER_TEST_ARGS\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("UGITGO_APP", app)
	t.Setenv("UGITGO_LAUNCHER_TEST_ARGS", output)
	physicalRepo, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{repo}, {"./" + filepath.Base(repo)}, {"--", "./" + filepath.Base(repo)}} {
		cmd := exec.Command("/bin/sh", append([]string{launcher}, args...)...)
		cmd.Dir = root
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("ugitgo %q: %v: %s", args, err, data)
		}
		data, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Join([]string{"-n", "-a", app, "--args", physicalRepo, ""}, "\n")
		if string(data) != want {
			t.Fatalf("LaunchServices received %q, want %q", data, want)
		}
	}
	if err := os.Remove(output); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", launcher, filepath.Join(root, "missing"))
	if err := cmd.Run(); err == nil {
		t.Fatal("the launcher accepted a nonexistent directory")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("an invalid path launched the application")
	}
	if _, err := os.Stat(filepath.Join(root, "UNEXPECTED")); !os.IsNotExist(err) {
		t.Fatal("a repository path was interpreted as shell code")
	}
	executable := filepath.Join(app, "Contents", "MacOS", "ugitgo")
	if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if data, err := exec.Command("/bin/sh", launcher, "agent", "help").CombinedOutput(); err != nil || string(data) != "agent\nhelp\n" {
		t.Fatalf("headless launch: %v, output %q", err, data)
	}
	legacyExecutable := filepath.Join(app, "Contents", "MacOS", "lazygitGo")
	if err := os.Remove(executable); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyExecutable, []byte("#!/bin/sh\nprintf 'legacy:%s\\n' \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := exec.Command("/bin/sh", launcher, "agent", "help").CombinedOutput()
	if err == nil {
		t.Fatal("headless launch fell back to the legacy executable")
	}
	if want := "No ugitgo executable in " + app; !strings.Contains(string(data), want) {
		t.Fatalf("headless launch error = %q, want it to contain %q", data, want)
	}
	t.Setenv("UGITGO_APP", filepath.Join(root, "missing.app"))
	data, err = exec.Command("/bin/sh", launcher).CombinedOutput()
	if err == nil {
		t.Fatal("launcher accepted a missing application bundle")
	}
	if want := "set UGITGO_APP to its location."; !strings.Contains(string(data), want) {
		t.Fatalf("missing bundle error = %q, want it to contain %q", data, want)
	}
	if runtime.GOOS == "linux" {
		// Use a temporary home and keep system Applications out of the test.
		// A macOS developer may have one of the real apps installed there.
		t.Setenv("HOME", root)
		t.Setenv("UGITGO_APP", "")
		homeApps := filepath.Join(root, "Applications")
		newBundle := filepath.Join(homeApps, "ugitgo.app")
		legacyBundle := filepath.Join(homeApps, "lazygitGo.app")
		for _, bundle := range []string{newBundle, legacyBundle} {
			if err := os.MkdirAll(bundle, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if data, err := exec.Command("/bin/sh", launcher).CombinedOutput(); err != nil {
			t.Fatalf("launch: %v: %s", err, data)
		}
		data, err := os.ReadFile(output)
		if err != nil || string(data) != "-a\n"+newBundle+"\n" {
			t.Fatalf("launch: arguments = %q, error = %v", data, err)
		}
		if err := os.RemoveAll(newBundle); err != nil {
			t.Fatal(err)
		}
		if data, err := exec.Command("/bin/sh", launcher).CombinedOutput(); err == nil {
			t.Fatalf("launcher fell back to legacy bundle %q: %s", legacyBundle, data)
		} else if !strings.Contains(string(data), "ugitgo.app was not found.") {
			t.Fatalf("legacy fallback error = %q", data)
		}
	}
}
