//go:build !unix

package app

import (
	"errors"
	"os"
)

const professionalCreationSafeSupported = false

// The legacy path remains available, but without descriptor-safe cleanup we
// never remove a directory whose ownership cannot be proved.
func professionalPrepareDirectory(path string, safe bool) (func(bool), error) {
	if safe {
		return func(bool) {}, errors.New("safe initial files are not available on this platform")
	}
	return func(bool) {}, os.MkdirAll(path, 0755)
}
func professionalSafeDirectory(string, bool) (*os.File, error) {
	return nil, errors.New("safe repository creation is not available on this platform")
}
func professionalCreateInitialFiles(string, map[string]string, func() error) error {
	return errors.New("safe repository creation is not available on this platform")
}
