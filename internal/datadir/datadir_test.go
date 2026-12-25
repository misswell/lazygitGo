package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDataDirPrecedence(t *testing.T) {
	newEnvironment := filepath.Join(t.TempDir(), "environment")
	legacyEnvironment := filepath.Join(t.TempDir(), "legacy")
	t.Setenv(DataDirEnvironment, newEnvironment)
	t.Setenv(LegacyDataDirEnvironment, legacyEnvironment)
	explicit := filepath.Join(t.TempDir(), "explicit")
	resolved, err := ResolveDataDir(explicit)
	if err != nil || resolved != explicit {
		t.Fatalf("explicit data dir = %q, %v; want %q", resolved, err, explicit)
	}
	resolved, err = ResolveDataDir("")
	if err != nil || resolved != newEnvironment {
		t.Fatalf("environment data dir = %q, %v; want %q", resolved, err, newEnvironment)
	}
}

func TestResolveDataDirUserDefault(t *testing.T) {
	t.Setenv(DataDirEnvironment, "")
	t.Setenv(LegacyDataDirEnvironment, filepath.Join(t.TempDir(), "old-environment"))
	resolved, err := ResolveDataDir("")
	if err != nil {
		t.Fatalf("resolve default data dir: %v", err)
	}
	configDir, configErr := os.UserConfigDir()
	if configErr != nil {
		t.Fatalf("user config dir: %v", configErr)
	}
	if want := filepath.Clean(filepath.Join(configDir, DataDirectoryName)); resolved != want {
		t.Fatalf("default data dir = %q, want %q", resolved, want)
	}
	if DataDirectoryName != "ugitgo" || DataDirectoryName == LegacyDataDirectoryName {
		t.Fatalf("new and legacy data directories = %q, %q", DataDirectoryName, LegacyDataDirectoryName)
	}
}

func TestLegacyDataDirIsReadOnlySource(t *testing.T) {
	legacy := filepath.Join(t.TempDir(), "legacy")
	t.Setenv(LegacyDataDirEnvironment, legacy)
	if got, err := LegacyDataDir(); err != nil || got != legacy {
		t.Fatalf("legacy data dir = %q, %v; want %q", got, err, legacy)
	}
	t.Setenv(LegacyDataDirEnvironment, "")
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(configDir, LegacyDataDirectoryName)
	if got, err := LegacyDataDir(); err != nil || got != want {
		t.Fatalf("default legacy data dir = %q, %v; want %q", got, err, want)
	}
}

func TestMigrateDataDirectoryCopiesUserDataWithoutWritingLegacy(t *testing.T) {
	source := t.TempDir()
	destination := filepath.Join(t.TempDir(), "ugitgo")
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"settings.json":                `{"legacy":true}`,
		"recent-repositories.json":     `["/work/one"]`,
		"overview-repositories.json":   `["/work/two"]`,
		"open-tabs.json":               `["/work/three"]`,
		"layout.json":                  `{"list":40}`,
		"command-palette-history.json": `["help"]`,
		"hook-runs.jsonl":              "{\"ok\":true}\n",
		"ssh_known_hosts":              "example.test ssh-ed25519 AAAA\n",
	} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"workbench", "workspaces", "editor-recovery", "git-config-backups"} {
		if err := os.MkdirAll(filepath.Join(source, name, "nested"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, name, "nested", "state.json"), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "cache.bin"), []byte("cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(source, "tools", "lsp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "tools", "lsp", "server"), []byte("tool"), 0o700); err != nil {
		t.Fatal(err)
	}
	large := filepath.Join(source, "editor-recovery", "large.bin")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxMigrationFileSize + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(destination, "settings.json"), []byte(`{"new":true}`), 0o600); err != nil {
		t.Fatal(err)
	}

	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(source, "bookmarks.json")); err != nil {
		t.Logf("symlinks unavailable: %v", err)
	}

	if err := MigrateDataDirectory(source, destination); err != nil {
		t.Fatalf("migrate legacy data: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(destination, "settings.json")); err != nil || string(data) != `{"new":true}` {
		t.Fatalf("existing destination settings = %q, %v", data, err)
	}
	for _, name := range []string{
		"recent-repositories.json",
		"overview-repositories.json",
		"open-tabs.json",
		"layout.json",
		"command-palette-history.json",
		"hook-runs.jsonl",
		"ssh_known_hosts",
	} {
		sourceData, sourceErr := os.ReadFile(filepath.Join(source, name))
		destinationData, destinationErr := os.ReadFile(filepath.Join(destination, name))
		if sourceErr != nil || destinationErr != nil || string(sourceData) != string(destinationData) {
			t.Fatalf("migrated %s = %q (%v), want %q (%v)", name, destinationData, destinationErr, sourceData, sourceErr)
		}
	}
	for _, name := range []string{"workbench", "workspaces", "editor-recovery", "git-config-backups"} {
		if data, err := os.ReadFile(filepath.Join(destination, name, "nested", "state.json")); err != nil || string(data) != name {
			t.Fatalf("migrated %s state = %q, %v", name, data, err)
		}
	}
	for _, absent := range []string{
		"bookmarks.json",
		"cache.bin",
		filepath.Join("tools", "lsp", "server"),
		filepath.Join("editor-recovery", "large.bin"),
	} {
		if _, err := os.Lstat(filepath.Join(destination, absent)); !os.IsNotExist(err) {
			t.Errorf("migration copied %s: %v", absent, err)
		}
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "outside" {
		t.Fatalf("symlink target changed: %q, %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(source, "settings.json")); err != nil || string(data) != `{"legacy":true}` {
		t.Fatalf("legacy settings changed: %q, %v", data, err)
	}
	if err := MigrateDataDirectory(source, destination); err != nil {
		t.Fatalf("second migration: %v", err)
	}
	if err := MigrateDataDirectory(source, filepath.Join(source, "nested-destination")); err == nil {
		t.Fatal("migration accepted a destination inside the legacy directory")
	}
}

func TestAutomaticMigrationRunsOnlyOnce(t *testing.T) {
	source := t.TempDir()
	destination := filepath.Join(t.TempDir(), "ugitgo")
	t.Setenv(LegacyDataDirEnvironment, source)
	if err := os.WriteFile(filepath.Join(source, "settings.json"), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "layout.json"), []byte(`{"list":40}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EnsureLegacyDataMigrated(destination); err != nil {
		t.Fatalf("automatic migration: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, legacyMigrationMarker)); err != nil {
		t.Fatalf("migration marker: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(destination, "layout.json")); err != nil || string(data) != `{"list":40}` {
		t.Fatalf("migrated layout = %q, %v", data, err)
	}

	if err := os.Remove(filepath.Join(destination, "layout.json")); err != nil {
		t.Fatal(err)
	}
	notDirectory := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(notDirectory, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(LegacyDataDirEnvironment, notDirectory)
	if err := EnsureLegacyDataMigrated(destination); err != nil {
		t.Fatalf("second automatic migration read the legacy source: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(destination, "layout.json")); !os.IsNotExist(err) {
		t.Fatalf("deleted layout returned on the next launch: %v", err)
	}

	t.Setenv(LegacyDataDirEnvironment, source)
	if err := MigrateLegacyDataDirectory(destination); err != nil {
		t.Fatalf("manual migration after the automatic pass: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, "layout.json")); err != nil {
		t.Fatalf("manual migration did not restore the missing file: %v", err)
	}
}

func TestAutomaticMigrationMarksAnAbsentLegacyDirectoryComplete(t *testing.T) {
	source := filepath.Join(t.TempDir(), "legacy")
	destination := filepath.Join(t.TempDir(), "ugitgo")
	t.Setenv(LegacyDataDirEnvironment, source)
	if err := EnsureLegacyDataMigrated(destination); err != nil {
		t.Fatalf("first migration with no legacy directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, legacyMigrationMarker)); err != nil {
		t.Fatalf("missing legacy directory did not record completion: %v", err)
	}
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "settings.json"), []byte(`{"late":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EnsureLegacyDataMigrated(destination); err != nil {
		t.Fatalf("second migration: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(destination, "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("a legacy directory created after the first launch was read: %v", err)
	}
}

func TestAutomaticMigrationFailureCanRetry(t *testing.T) {
	source := t.TempDir()
	destination := filepath.Join(t.TempDir(), "ugitgo")
	t.Setenv(LegacyDataDirEnvironment, source)
	if err := os.WriteFile(filepath.Join(source, "settings.json"), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(source, "workbench"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "workbench", "config.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(destination, "workbench")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EnsureLegacyDataMigrated(destination); err == nil {
		t.Fatal("automatic migration succeeded despite the destination conflict")
	}
	if _, err := os.Lstat(filepath.Join(destination, legacyMigrationMarker)); !os.IsNotExist(err) {
		t.Fatalf("failed migration wrote a completion marker: %v", err)
	}
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if err := EnsureLegacyDataMigrated(destination); err != nil {
		t.Fatalf("retry after fixing the conflict: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, legacyMigrationMarker)); err != nil {
		t.Fatalf("successful retry did not write the marker: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(destination, "workbench", "config.json")); err != nil || string(data) != `{}` {
		t.Fatalf("retried migration copied %q, %v", data, err)
	}
}
