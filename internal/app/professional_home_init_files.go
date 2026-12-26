package app

import "fmt"

// professionalStartedInitError means Git initialization actually ran. Its
// effects cannot be safely reversed by the picker.
type professionalStartedInitError struct{ err error }

func (e professionalStartedInitError) Error() string { return e.err.Error() }
func (e professionalStartedInitError) Unwrap() error { return e.err }

// Cancellation never removes files already written, even if Git has not started.
type professionalPreserveInitialFilesError struct{ err error }

func (e professionalPreserveInitialFilesError) Error() string { return e.err.Error() }
func (e professionalPreserveInitialFilesError) Unwrap() error { return e.err }

var professionalIgnoreTemplates = map[string]string{
	"Go":     "# Go\n/bin/\n*.test\n*.out\n",
	"Node":   "# Node.js\nnode_modules/\ndist/\n.env\n",
	"Python": "# Python\n__pycache__/\n*.py[cod]\n.venv/\n",
	"macOS":  "# macOS\n.DS_Store\n.AppleDouble\n.LSOverride\n",
}

func professionalInitialFiles(readme bool, template string) (map[string]string, error) {
	files := make(map[string]string)
	if readme {
		files["README.md"] = "# New repository\n"
	}
	if template != "" {
		content, ok := professionalIgnoreTemplates[template]
		if !ok {
			return nil, fmt.Errorf("unknown Git ignore template")
		}
		files[".gitignore"] = content
	}
	return files, nil
}
