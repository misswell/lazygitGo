//go:build unix

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/unix"
)

const professionalCreationSafeSupported = true

// On macOS only these exact system links are accepted. We inspect the link
// itself and traverse /private directly, so a replacement is never followed.
func professionalSystemAlias(path string) (string, error) {
	if runtime.GOOS != "darwin" {
		return path, nil
	}
	for _, name := range []string{"tmp", "var"} {
		prefix := "/" + name
		if path != prefix && !strings.HasPrefix(path, prefix+"/") {
			continue
		}
		target, err := os.Readlink(prefix)
		if err != nil {
			if info, statErr := os.Lstat(prefix); statErr == nil && info.IsDir() {
				return path, nil
			}
			return "", fmt.Errorf("inspect system directory %s: %w", prefix, err)
		}
		if target != "private/"+name && target != "/private/"+name {
			return "", fmt.Errorf("unexpected system directory link %s", prefix)
		}
		return "/private/" + name + strings.TrimPrefix(path, prefix), nil
	}
	return path, nil
}

type professionalCreatedDirectory struct {
	parent int
	name   string
	dev    uint64
	ino    uint64
}

// The returned cleanup closes retained directory handles. When requested it
// removes only directories created by this call whose identities still match;
// unlinkat with AT_REMOVEDIR leaves every nonempty directory untouched.
func professionalPrepareDirectory(path string, safe bool) (func(bool), error) {
	if !filepath.IsAbs(path) {
		return func(bool) {}, fmt.Errorf("repository path must be absolute")
	}
	if safe {
		var err error
		path, err = professionalSystemAlias(filepath.Clean(path))
		if err != nil {
			return func(bool) {}, err
		}
	}
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return func(bool) {}, err
	}
	var created []professionalCreatedDirectory
	cleanup := func(remove bool) {
		for i := len(created) - 1; i >= 0; i-- {
			entry := created[i]
			if remove {
				var st unix.Stat_t
				if unix.Fstatat(entry.parent, entry.name, &st, unix.AT_SYMLINK_NOFOLLOW) == nil && uint64(st.Dev) == entry.dev && st.Ino == entry.ino {
					_ = unix.Unlinkat(entry.parent, entry.name, unix.AT_REMOVEDIR)
				}
			}
			unix.Close(entry.parent)
		}
		created = nil
	}
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC
	if safe {
		flags |= unix.O_NOFOLLOW
	}
	for _, part := range strings.Split(strings.TrimPrefix(filepath.Clean(path), "/"), "/") {
		if part == "" {
			continue
		}
		next, openErr := unix.Openat(fd, part, flags, 0)
		if openErr == unix.ENOENT {
			mkErr := unix.Mkdirat(fd, part, 0755)
			if mkErr == nil {
				parent, dupErr := unix.Dup(fd)
				var st unix.Stat_t
				statErr := unix.Fstatat(fd, part, &st, unix.AT_SYMLINK_NOFOLLOW)
				if dupErr != nil || statErr != nil {
					if dupErr == nil {
						unix.Close(parent)
					}
					unix.Close(fd)
					cleanup(false)
					return func(bool) {}, fmt.Errorf("track created directory")
				}
				created = append(created, professionalCreatedDirectory{parent, part, uint64(st.Dev), st.Ino})
			} else if mkErr != unix.EEXIST {
				unix.Close(fd)
				return cleanup, mkErr
			}
			next, openErr = unix.Openat(fd, part, flags, 0)
		}
		unix.Close(fd)
		if openErr != nil {
			return cleanup, fmt.Errorf("unsafe or inaccessible repository directory %q: %w", part, openErr)
		}
		fd = next
	}
	unix.Close(fd)
	return cleanup, nil
}

// Existing paths are traversed with no symlink following. Creation is handled
// separately, with tracked ownership, by professionalPrepareDirectory.
func professionalSafeDirectory(path string, create bool) (*os.File, error) {
	if create {
		return nil, fmt.Errorf("use tracked directory creation")
	}
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("repository path must be absolute")
	}
	path, err := professionalSystemAlias(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" {
			continue
		}
		next, err := unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return nil, fmt.Errorf("unsafe or inaccessible repository directory %q: %w", part, err)
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), path), nil
}

func professionalCreateInitialFiles(path string, files map[string]string, initialize func() error) error {
	dir, err := professionalSafeDirectory(path, false)
	if err != nil {
		return err
	}
	defer dir.Close()
	fd := int(dir.Fd())
	// Check all requested names before making any file.
	for name := range files {
		if name != "README.md" && name != ".gitignore" {
			return fmt.Errorf("invalid initial file")
		}
		var st unix.Stat_t
		err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW)
		if err == nil {
			return fmt.Errorf("%s already exists", name)
		}
		if err != unix.ENOENT {
			return fmt.Errorf("check %s: %w", name, err)
		}
	}
	type createdFile struct {
		name string
		dev  uint64
		ino  uint64
	}
	var created []createdFile
	rollback := func() {
		for _, file := range created {
			var st unix.Stat_t
			if unix.Fstatat(fd, file.name, &st, unix.AT_SYMLINK_NOFOLLOW) == nil && uint64(st.Dev) == file.dev && st.Ino == file.ino {
				_ = unix.Unlinkat(fd, file.name, 0)
			}
		}
	}
	for name, content := range files {
		if name != "README.md" && name != ".gitignore" {
			rollback()
			return fmt.Errorf("invalid initial file")
		}
		out, err := unix.Openat(fd, name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0644)
		if err != nil {
			rollback()
			return fmt.Errorf("create %s: %w", name, err)
		}
		var st unix.Stat_t
		if err := unix.Fstat(out, &st); err != nil {
			unix.Close(out)
			rollback()
			return err
		}
		created = append(created, createdFile{name, uint64(st.Dev), st.Ino})
		file := os.NewFile(uintptr(out), name)
		_, writeErr := file.WriteString(content)
		closeErr := file.Close()
		if writeErr != nil {
			rollback()
			return writeErr
		}
		if closeErr != nil {
			rollback()
			return closeErr
		}
	}
	if initialize != nil {
		if err := initialize(); err != nil {
			var started professionalStartedInitError
			var preserve professionalPreserveInitialFilesError
			if !errors.As(err, &started) && !errors.As(err, &preserve) {
				rollback()
			}
			return err
		}
	}
	return nil
}
