// Package datadir resolves the per-user directory that holds the app's data.
package datadir

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// DataDirEnvironment names the environment variable used as the data
	// directory fallback.
	DataDirEnvironment = "UGITGO_AGENT_DATA_DIR"

	// LegacyDataDirEnvironment names the previous application's data override.
	// It is only a source for migration; the new application never writes to it.
	LegacyDataDirEnvironment = "LAZYGITGO_AGENT_DATA_DIR"

	// DataDirectoryName is the per-user directory, under the user config
	// directory, that holds the app's data.
	DataDirectoryName = "ugitgo"

	// LegacyDataDirectoryName is where releases of the previous application kept
	// their data. It is read during migration and never modified.
	LegacyDataDirectoryName = "lazygitGo"

	maxMigrationFileSize     = 16 << 20
	legacyMigrationMarker    = ".legacy-data-migrated"
	legacyMigrationCompleted = "ugitgo legacy data migration complete\n"
)

var legacyMigrationFiles = []string{
	"settings.json",
	"recent-repositories.json",
	"overview-repositories.json",
	"open-tabs.json",
	"layout.json",
	"bookmarks.json",
	"command-palette-history.json",
	"hook-runs.jsonl",
	"ssh_known_hosts",
}

var legacyMigrationDirs = []string{
	"workbench",
	"workspaces",
	"editor-recovery",
	"git-config-backups",
}

// ResolveDataDir applies the explicit, environment, then per-user default
// precedence. The desktop app and any command-line tools must be configured
// with this same directory to share data.
func ResolveDataDir(explicit string) (string, error) {
	dir := strings.TrimSpace(explicit)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv(DataDirEnvironment))
	}
	if dir != "" {
		return cleanAbsolutePath(dir)
	}
	return defaultDataDir(DataDirectoryName)
}

// LegacyDataDir resolves the previous application's data directory. It is a
// read-only migration source and must never be returned by ResolveDataDir.
func LegacyDataDir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv(LegacyDataDirEnvironment)); dir != "" {
		return cleanAbsolutePath(dir)
	}
	return defaultDataDir(LegacyDataDirectoryName)
}

func defaultDataDir(name string) (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	if strings.TrimSpace(configDir) == "" {
		return "", errors.New("user config directory is empty; set --data-dir or " + DataDirEnvironment)
	}
	return cleanAbsolutePath(filepath.Join(configDir, name))
}

func cleanAbsolutePath(dir string) (string, error) {
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve data directory: %w", err)
	}
	return filepath.Clean(absolute), nil
}

// MigrateLegacyDataDirectory copies the previous application's user files into
// destination on demand without modifying the source. Existing destination
// files win. Automatic startup migration uses EnsureLegacyDataMigrated instead.
func MigrateLegacyDataDirectory(destination string) error {
	source, err := LegacyDataDir()
	if err != nil {
		return err
	}
	return MigrateDataDirectory(source, destination)
}

// EnsureLegacyDataMigrated performs the automatic migration at most once.
// Success, including finding no legacy directory on the first launch, records
// a marker in destination. Later launches return before reading the legacy
// directory, so files the user removed do not come back. A failed migration
// does not write the marker and is retried next launch.
func EnsureLegacyDataMigrated(destination string) error {
	dst, err := cleanAbsolutePath(destination)
	if err != nil {
		return err
	}
	marker := filepath.Join(dst, legacyMigrationMarker)
	if _, err := os.Lstat(marker); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect legacy migration marker: %w", err)
	}
	source, err := LegacyDataDir()
	if err != nil {
		return err
	}
	info, err := os.Lstat(source)
	if errors.Is(err, os.ErrNotExist) {
		return writeLegacyMigrationMarker(dst)
	}
	if err != nil {
		return fmt.Errorf("inspect legacy data directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("legacy data path %q is not a directory", source)
	}
	if err := MigrateDataDirectory(source, dst); err != nil {
		return err
	}
	return writeLegacyMigrationMarker(dst)
}

func writeLegacyMigrationMarker(destination string) error {
	if err := os.MkdirAll(destination, 0o700); err != nil {
		return fmt.Errorf("create ugitgo data directory: %w", err)
	}
	path := filepath.Join(destination, legacyMigrationMarker)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create legacy migration marker: %w", err)
	}
	_, writeErr := file.WriteString(legacyMigrationCompleted)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write legacy migration marker: %w", err)
	}
	return nil
}

// MigrateDataDirectory copies known user configuration and state from source
// to destination. It never removes source data, follows links, overwrites an
// existing destination file, or copies caches and downloaded tools.
func MigrateDataDirectory(source, destination string) error {
	src, err := cleanAbsolutePath(source)
	if err != nil {
		return err
	}
	dst, err := cleanAbsolutePath(destination)
	if err != nil {
		return err
	}
	if src == dst {
		return nil
	}
	if rel, err := filepath.Rel(src, dst); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("migration destination %q is inside legacy directory %q", dst, src)
	}
	info, err := os.Lstat(src)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect legacy data directory: %w", err)
	}
	if !info.IsDir() {
		return nil
	}
	if info, err := os.Lstat(dst); err == nil && !info.IsDir() {
		return fmt.Errorf("data directory %q is not a directory", dst)
	}

	var migrationErrors []error
	for _, name := range legacyMigrationFiles {
		if err := copyMigrationFile(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
			migrationErrors = append(migrationErrors, err)
		}
	}
	for _, name := range legacyMigrationDirs {
		migrationErrors = append(migrationErrors, copyMigrationDir(filepath.Join(src, name), filepath.Join(dst, name))...)
	}
	return errors.Join(migrationErrors...)
}

func copyMigrationDir(source, destination string) []error {
	info, err := os.Lstat(source)
	if errors.Is(err, os.ErrNotExist) || err == nil && !info.IsDir() {
		return nil
	}
	if err != nil {
		return []error{fmt.Errorf("inspect legacy directory %s: %w", source, err)}
	}

	var migrationErrors []error
	walkErr := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			migrationErrors = append(migrationErrors, fmt.Errorf("read legacy directory entry %s: %w", path, err))
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			migrationErrors = append(migrationErrors, fmt.Errorf("map legacy directory entry %s: %w", path, err))
			return nil
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			if err := ensureMigrationDir(target); err != nil {
				migrationErrors = append(migrationErrors, err)
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if err := copyMigrationFile(path, target); err != nil {
			migrationErrors = append(migrationErrors, err)
		}
		return nil
	})
	if walkErr != nil {
		migrationErrors = append(migrationErrors, fmt.Errorf("walk legacy directory %s: %w", source, walkErr))
	}
	return migrationErrors
}

func ensureMigrationDir(path string) error {
	info, err := os.Lstat(path)
	if err == nil {
		if info.IsDir() {
			return nil
		}
		return fmt.Errorf("migration destination %q is not a directory", path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect migration directory %s: %w", path, err)
	}
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create migration directory %s: %w", path, err)
	}
	return nil
}

func copyMigrationFile(source, destination string) error {
	info, err := os.Lstat(source)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect legacy file %s: %w", source, err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxMigrationFileSize {
		return nil
	}
	if _, err := os.Lstat(destination); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect migration destination %s: %w", destination, err)
	}

	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open legacy file %s: %w", source, err)
	}
	defer input.Close()
	opened, err := input.Stat()
	if err != nil {
		return fmt.Errorf("inspect legacy file %s: %w", source, err)
	}
	if !opened.Mode().IsRegular() || opened.Size() > maxMigrationFileSize {
		return nil
	}
	if err := ensureMigrationDir(filepath.Dir(destination)); err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create migrated file %s: %w", destination, err)
	}
	written, copyErr := io.Copy(output, io.LimitReader(input, maxMigrationFileSize+1))
	closeErr := output.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(destination)
		return fmt.Errorf("copy legacy file %s: %w", source, errors.Join(copyErr, closeErr))
	}
	if written > maxMigrationFileSize {
		_ = os.Remove(destination)
	}
	return nil
}
