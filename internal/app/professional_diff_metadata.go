package app

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const professionalDiffMetadataLimit = 4 << 20

type professionalDiffMetadataRequest struct {
	patch, whole, root, path string
	staged, remote           bool
}

type professionalDiffSideMetadata struct {
	encoding, ending string
}

type professionalDiffMetadata struct {
	old, new professionalDiffSideMetadata
}

// Whole patches are already read off the UI thread by the diff viewer. Verify
// that their first and last context reach the file boundaries before deriving
// metadata; partial hunks and large or binary patches must not imply a format.
func professionalDiffFullTexts(patch string, whole bool) (string, string, bool, bool, bool) {
	if len(patch) == 0 || len(patch) > professionalDiffMetadataLimit {
		return "", "", false, false, false
	}
	file, ok := singleFilePatch(patch)
	if !ok || len(file.Hunks) != 1 {
		return "", "", false, false, false
	}
	oldPresent, newPresent := file.OldName != "", file.NewName != ""
	if !whole && oldPresent && newPresent {
		return "", "", false, false, false
	}
	hunk := file.Hunks[0]
	if oldPresent && hunk.OldStart != 1 || newPresent && hunk.NewStart != 1 {
		return "", "", false, false, false
	}
	if whole {
		trailing := 0
		for i := len(hunk.Lines) - 1; i >= 0; i-- {
			line := hunk.Lines[i]
			if strings.HasPrefix(line, "\\") {
				continue
			}
			if !strings.HasPrefix(line, " ") {
				break
			}
			trailing++
		}
		if trailing >= wholeFileContextLines {
			return "", "", false, false, false
		}
	}
	oldText, newText := patchTexts(file)
	return oldText, newText, oldPresent, newPresent, true
}

func professionalDiffInspectText(text string) professionalDiffSideMetadata {
	if len(text) == 0 || len(text) > professionalDiffMetadataLimit || !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return professionalDiffSideMetadata{}
	}
	var lf, crlf, cr int
	for i := 0; i < len(text); i++ {
		if text[i] < 0x20 && text[i] != '\n' && text[i] != '\r' && text[i] != '\t' {
			return professionalDiffSideMetadata{}
		}
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				crlf++
				i++
			} else {
				cr++
			}
		case '\n':
			lf++
		}
	}
	ending := ""
	switch {
	case lf > 0 && crlf == 0 && cr == 0:
		ending = "LF"
	case crlf > 0 && lf == 0 && cr == 0:
		ending = "CRLF"
	case cr > 0 && lf == 0 && crlf == 0:
		ending = "CR"
	case lf+crlf+cr > 0:
		ending = "Mixed"
	}
	return professionalDiffSideMetadata{encoding: "UTF-8", ending: ending}
}

func professionalDiffReadWorking(root, name string) (string, bool) {
	if root == "" || name == "" || filepath.IsAbs(name) {
		return "", false
	}
	clean := filepath.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", false
	}
	directory, err := os.OpenRoot(root)
	if err != nil {
		return "", false
	}
	defer directory.Close()
	info, err := directory.Lstat(clean)
	if err != nil || !info.Mode().IsRegular() || info.Size() > professionalDiffMetadataLimit {
		return "", false
	}
	file, err := directory.Open(clean)
	if err != nil {
		return "", false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || opened.Size() > professionalDiffMetadataLimit || !os.SameFile(info, opened) {
		return "", false
	}
	content, err := io.ReadAll(io.LimitReader(file, professionalDiffMetadataLimit+1))
	if err != nil || len(content) > professionalDiffMetadataLimit {
		return "", false
	}
	after, err := file.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(opened, after) || after.Size() != opened.Size() ||
		int64(len(content)) != after.Size() || !after.ModTime().Equal(opened.ModTime()) {
		return "", false
	}
	current, err := directory.Lstat(clean)
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(opened, current) {
		return "", false
	}
	return string(content), true
}

func professionalDiffReadMetadata(request professionalDiffMetadataRequest) professionalDiffMetadata {
	patch, whole := request.whole, true
	if patch == "" {
		patch, whole = request.patch, false
	}
	oldText, newText, oldPresent, newPresent, complete := professionalDiffFullTexts(patch, whole)
	if !complete {
		return professionalDiffMetadata{}
	}
	result := professionalDiffMetadata{}
	if oldPresent {
		result.old = professionalDiffInspectText(oldText)
	}
	if !newPresent {
		return result
	}
	if request.staged {
		result.new = professionalDiffInspectText(newText)
		return result
	}
	if request.remote {
		return result
	}
	working, ok := professionalDiffReadWorking(request.root, request.path)
	if !ok {
		return result
	}
	// Git may normalize CRLF for the diff. Accept that one known conversion;
	// anything else may be a stale or filtered diff and stays unknown.
	if working != newText && !bytes.Equal(bytes.ReplaceAll([]byte(working), []byte("\r\n"), []byte("\n")), []byte(newText)) {
		return result
	}
	result.new = professionalDiffInspectText(working)
	return result
}

// Mirror readWorkingTreeDiff. Moving a file to Pending does not turn its
// HEAD-to-worktree diff into an index diff.
func (a *app) professionalDiffUsesIndex(staged bool) bool {
	_, combined := a.session.(repository.WorkingTreeDiffSession)
	return staged && !(combined && a.professionalPendingIndependent())
}

// One component owns one asynchronous metadata read. The title and the
// side headings share its result so changing the layout cannot race two reads.
func (a *app) professionalDiffMetadataState(change changeRow) *ui.Signal[professionalDiffMetadata] {
	window := ui.Current()
	result := ui.NewSignal(professionalDiffMetadata{})
	var cancel context.CancelFunc
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.Watch(live(func() professionalDiffMetadataRequest {
		if a.diffLoading || a.diffOptions.IgnoreWhitespace || a.diffState == nil || a.diffKey != change.file.Path+"\x00"+change.sideKey() {
			return professionalDiffMetadataRequest{}
		}
		return professionalDiffMetadataRequest{patch: a.diffPatch, whole: a.diffWhole, root: a.snapshot.Root,
			path: change.file.Path, staged: a.professionalDiffUsesIndex(change.staged), remote: a.location.IsRemote()}
	}), func(request, _ professionalDiffMetadataRequest) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		result.Set(professionalDiffMetadata{})
		if request.patch == "" && request.whole == "" {
			return
		}
		ctx, stop := context.WithCancel(context.Background())
		cancel = stop
		go func() {
			metadata := professionalDiffReadMetadata(request)
			if ctx.Err() != nil {
				return
			}
			window.Post(func() {
				if ctx.Err() == nil {
					result.Set(metadata)
				}
			})
		}()
	})
	return result
}

func professionalDiffMetadataEncoding(result *ui.Signal[professionalDiffMetadata]) {
	ui.DynamicOn(result.Get, func(metadata professionalDiffMetadata) {
		if metadata.new.encoding != "" {
			ui.Text(metadata.new.encoding).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true))
		}
	})
}

func (a *app) professionalDiffMetadataSides(result *ui.Signal[professionalDiffMetadata], staged bool) {
	ui.Show(live(func() bool {
		metadata := result.Get()
		return a.diffSplit && (metadata.old.encoding != "" || metadata.new.encoding != "")
	}), func() {
		ui.DynamicOn(result.Get, func(metadata professionalDiffMetadata) {
			ending := func(value string) string {
				if value == "" {
					return "—"
				}
				return tr(value)
			}
			ui.Text(tr("Base version")+" "+ending(metadata.old.ending)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			label := "Local changes"
			if a.professionalDiffUsesIndex(staged) {
				label = "Staged changes"
			}
			ui.Text(tr(label)+" "+ending(metadata.new.ending)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
}

func (a *app) professionalDiffMetadataView(change changeRow) {
	result := a.professionalDiffMetadataState(change)
	professionalDiffMetadataEncoding(result)
	a.professionalDiffMetadataSides(result, change.staged)
}
