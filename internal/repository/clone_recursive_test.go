package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCloneRecursiveArguments(t *testing.T) {
	got := strings.Join(cloneArguments(CloneOptions{RecurseSubmodules: true, Branch: "main"}), " ")
	if got != "clone --progress --recurse-submodules --branch main" {
		t.Fatalf("recursive clone arguments = %q", got)
	}
	if strings.Contains(strings.Join(cloneArguments(CloneOptions{}), " "), "recurse-submodules") {
		t.Fatal("zero-value options unexpectedly recurse into submodules")
	}
}

func TestCloneRecursivePreservesValidationAndCancellation(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "clone")
	options := CloneOptions{URL: "https://example.com/owner/repo.git", Destination: destination, RecurseSubmodules: true}
	normalized, err := NormalizeCloneOptions(options)
	if err != nil || !normalized.RecurseSubmodules {
		t.Fatalf("normalized recursive option = %t, %v", normalized.RecurseSubmodules, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := CloneRepository(ctx, options, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled recursive clone = %v", err)
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("canceled clone created its destination: %v", err)
	}
	options.URL = "file:///tmp/repository"
	if err := CloneRepository(context.Background(), options, nil); err == nil {
		t.Fatal("recursive clone accepted an unauthorized local remote")
	}
}

// The SSH shim executes Git's upload-pack command locally. This exercises real
// clone and nested submodule processes without an external server or file
// transport for the clones themselves.
func TestCloneRepositoryRecursiveSubmodulesAndUnsafeTransports(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the local SSH shim requires a POSIX shell")
	}
	root := t.TempDir()
	shim := filepath.Join(root, "ssh-shim")
	if err := os.WriteFile(shim, []byte("#!/bin/sh\nfor arg do last=$arg; done\nexec sh -c \"$last\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH_COMMAND", "sh '"+strings.ReplaceAll(shim, "'", "'\\''")+"'")
	t.Setenv("GIT_SSH_VARIANT", "ssh")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	config := filepath.Join(root, "gitconfig")
	if err := os.WriteFile(config, []byte("[protocol \"file\"]\n allow = always\n[protocol \"ext\"]\n allow = always\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)

	newRepo := func(name string) string {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "init", "--initial-branch=main")
		runGit(t, dir, "config", "user.name", "Clone Test")
		runGit(t, dir, "config", "user.email", "clone@example.com")
		if err := os.WriteFile(filepath.Join(dir, "content.txt"), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, dir, "add", "content.txt")
		runGit(t, dir, "commit", "-m", "initial")
		return dir
	}
	sshURL := func(dir string) string { return "ssh://test@localhost" + filepath.ToSlash(dir) }
	addSubmodule := func(parent, child, path string) {
		runGit(t, parent, "-c", "protocol.file.allow=always", "submodule", "add", child, path)
		runGit(t, parent, "config", "-f", ".gitmodules", "submodule."+path+".url", sshURL(child))
		runGit(t, parent, "add", ".gitmodules", path)
		runGit(t, parent, "commit", "-m", "add submodule")
	}
	leaf := newRepo("leaf")
	middle := newRepo("middle")
	addSubmodule(middle, leaf, "nested")
	parent := newRepo("parent")
	addSubmodule(parent, middle, "module")
	// This variable overrides Git's protocol.*.allow settings unless the
	// clone process removes the unsafe entries from the inherited allowlist.
	t.Setenv("GIT_ALLOW_PROTOCOL", "ssh:file:ext")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	plain := filepath.Join(root, "plain")
	if err := CloneRepository(ctx, CloneOptions{URL: sshURL(parent), Destination: plain}, nil); err != nil {
		t.Fatalf("ordinary clone: %v", err)
	}
	if _, err := os.Stat(filepath.Join(plain, "module", "content.txt")); !os.IsNotExist(err) {
		t.Fatalf("ordinary clone unexpectedly initialized submodule: %v", err)
	}
	recursive := filepath.Join(root, "recursive")
	if err := CloneRepository(ctx, CloneOptions{URL: sshURL(parent), Destination: recursive, RecurseSubmodules: true}, nil); err != nil {
		t.Fatalf("recursive clone: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(recursive, "module", "nested", "content.txt"))
	if err != nil || string(content) != "leaf" {
		t.Fatalf("nested submodule content = %q, %v", content, err)
	}

	for _, transport := range []string{"file", "ext"} {
		t.Run(transport, func(t *testing.T) {
			url := "file://" + filepath.ToSlash(middle)
			if transport == "ext" {
				url = "ext::touch " + filepath.Join(root, "external-helper-ran")
			}
			runGit(t, parent, "config", "-f", ".gitmodules", "submodule.module.url", url)
			runGit(t, parent, "add", ".gitmodules")
			runGit(t, parent, "commit", "-m", "unsafe submodule URL")
			err := CloneRepository(ctx, CloneOptions{URL: sshURL(parent), Destination: filepath.Join(root, "unsafe-"+transport), RecurseSubmodules: true}, nil)
			if err == nil || !strings.Contains(err.Error(), "transport '"+transport+"' not allowed") {
				t.Fatalf("unsafe %s submodule error = %v", transport, err)
			}
			if _, err := os.Stat(filepath.Join(root, "external-helper-ran")); !os.IsNotExist(err) {
				t.Fatalf("external helper marker exists: %v", err)
			}
		})
	}
}
