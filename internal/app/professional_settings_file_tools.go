package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	fileToolInvalid     = "Choose a local executable outside repositories. Scripts and shells are not supported."
	fileToolBadRule     = "Use a unique extension, a selected executable and each file placeholder exactly once."
	fileToolUnavailable = "Select a complete local text diff or a three-stage conflict in Changes, then open Settings."
	fileToolNoMatch     = "No valid tool matches this extension."
	fileToolFailure     = "Check the executable, arguments and output. Select the executable again after updates."
	fileToolScope       = "Only temporary copies are passed to the tool. Wait for it to close. Merge results can be saved separately."
	fileToolSaveError   = "Could not create the merged copy. Choose a new local file."
)

type fileToolEditor struct {
	index    int
	original fileToolRule
}

type fileToolResult struct{ path, text string }

// The settings tab owns the running job and its unsaved result, including
// when the user changes subpages or a resize rebuilds the controls.
type fileToolActivity struct {
	busy    *ui.Signal[bool]
	message *ui.Signal[string]
	merged  *ui.Signal[*fileToolResult]
}

func (a *app) professionalFileToolsPage() {
	tab := a.settingsTab
	if tab.fileTools == nil {
		tab.fileTools = &fileToolActivity{busy: ui.NewSignal(false), message: ui.NewSignal(""), merged: ui.NewSignal[*fileToolResult](nil)}
	}
	busy, message, merged := tab.fileTools.busy, tab.fileTools.message, tab.fileTools.merged
	window := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	settingsNote(tr(fileToolScope), 1)
	for _, merge := range []bool{false, true} {
		a.fileToolTable(merge, busy)
	}
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
		navPrimaryButton(tr("Open")).Label(tr("Open selected change")).Tooltip(tr("Open selected change")).
			Disabled(func() bool { return busy.Get() || merged.Get() != nil }).OnClick(handler(func() {
			snapshot, ok := a.fileToolSelection()
			if !ok {
				message.Set(tr(fileToolUnavailable))
				return
			}
			rule, ok := matchFileTool(a.settings.FileTools, snapshot.path, snapshot.merge)
			if !ok {
				message.Set(tr(fileToolNoMatch))
				return
			}
			a.askConfirm(confirmRequest{
				title: "Open selected change", message: snapshot.path, detail: rule.Program + "\n" + rule.Arguments + "\n" + tr(fileToolScope), confirmLabel: "Run",
				run: func() {
					if !alive || busy.Peek() {
						return
					}
					current, ok := a.fileToolSelection()
					selected, found := matchFileTool(a.settings.FileTools, snapshot.path, snapshot.merge)
					if !ok || current != snapshot || !found || selected != rule {
						message.Set(tr(fileToolUnavailable))
						return
					}
					busy.Set(true)
					message.Set("")
					go func() {
						defer a.recoverBackground()
						output, err := runFileTool(context.Background(), rule, snapshot, (*exec.Cmd).Run)
						window.Post(safeEvent0(func() {
							if a.settingsTab != tab {
								return
							}
							busy.Set(false)
							if err != nil {
								message.Set(tr(fileToolFailure))
								return
							}
							if rule.Merge {
								merged.Set(&fileToolResult{path: filepath.Join(snapshot.root, snapshot.path), text: output})
							}
							message.Set(tr("Done"))
						}))
					}()
				},
			})
		}))
		ui.Show(func() bool { return merged.Get() != nil }, func() {
			navButton(tr("Save merged copy")).Disabled(busy.Get).OnClick(handler(func() {
				item := merged.Peek()
				if item == nil {
					return
				}
				options := mygo.SaveDialogOptions{Parent: a.window, Title: tr("Save merged copy"), ButtonLabel: tr("Save"), DefaultPath: "merged-" + filepath.Base(item.path)}
				busy.Set(true)
				go func() {
					defer a.recoverBackground()
					path, err := mygo.Dialog.Save(options)
					if err == nil && path != "" {
						err = saveFileToolCopy(path, item.text)
					}
					window.Post(safeEvent0(func() {
						if a.settingsTab != tab {
							return
						}
						busy.Set(false)
						if errors.Is(err, context.Canceled) || err == nil && path == "" {
							return
						}
						if err != nil {
							message.Set(tr(fileToolSaveError))
							return
						}
						merged.Set(nil)
						message.Set(path)
					}))
				}()
			}))
			iconButton("Discard unsaved merge result", "Discard unsaved merge result", trashIcon, busy.Get, func() {
				if item := merged.Peek(); item != nil {
					a.askConfirm(confirmRequest{title: "Discard unsaved merge result", message: item.path, confirmLabel: "Discard unsaved merge result", destructive: true, run: func() { merged.Set(nil); message.Set("") }})
				}
			})
			label := func() string {
				if item := merged.Get(); item != nil {
					return item.path
				}
				return ""
			}
			ui.Text(label).Tooltip(label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		})
		ui.Show(busy.Get, func() { ui.Text(tr("Running…")) })
	})
	ui.Text(message.Get).Selectable().Style(s.TextColor(s.Palette.TextMuted))
}

func saveFileToolCopy(path, text string) error {
	if !localFileToolPath(path) {
		return os.ErrInvalid
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil || !localFileToolPath(dir) {
		return os.ErrInvalid
	}
	for _, part := range strings.Split(dir, string(filepath.Separator)) {
		if strings.EqualFold(part, ".git") {
			return os.ErrInvalid
		}
	}
	path = filepath.Join(dir, filepath.Base(path))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		return errors.Join(err, closeErr)
	}
	return nil
}

func fileToolCell(text string, width float32, header bool) {
	cell := ui.Text(text).Tooltip(text).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	if width == 0 {
		cell.Style(s.Grow(1), s.Basis(0))
	} else {
		cell.Style(s.Width(width), s.NoShrink(true))
	}
	if header {
		cell.Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	}
}

func (a *app) fileToolTable(merge bool, busy *ui.Signal[bool]) {
	title, add := "Diff tools", "Add diff tool"
	if merge {
		title, add = "Merge tools", "Add merge tool"
	}
	editor := ui.NewSignal[*fileToolEditor](nil)
	blocked := func() bool { return busy.Get() || editor.Get() != nil }
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Padding(12), settingsCard(0.45, 3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			revealSetting(ui.Text(tr(title)).Style(s.Grow(1), s.FontWeight(s.Bold)), title)
			navButton(tr("Add")).Label(tr(add)).Disabled(blocked).OnClick(handler(func() {
				editor.Set(&fileToolEditor{index: -1, original: fileToolRule{Merge: merge, Arguments: fileToolDefaultArguments(merge)}})
			}))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Direction(s.Horizontal), s.Overflow(s.ScrollX)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(630), s.NoShrink(true), s.Gap(6)).Children(func() {
				row := func(extension, name, path, args string, header bool, actions func()) {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.MinHeight(28)).Children(func() {
						fileToolCell(extension, 104, header)
						fileToolCell(name, 112, header)
						fileToolCell(path, 0, header)
						fileToolCell(args, 0, header)
						ui.Row().Style(s.Width(68), s.NoShrink(true), s.Gap(6)).Children(actions)
					})
				}
				row(tr("File extension"), tr("Tool"), tr("Path"), tr("Arguments"), true, func() {})
				ui.Divider()
				ui.DynamicOn(live(func() string {
					var b strings.Builder
					for _, r := range a.settings.FileTools {
						b.WriteString(r.Extension + "\x00" + r.Program + "\x00" + r.Arguments + "\x00" + r.Digest + "\x00")
						if r.Merge {
							b.WriteByte(1)
						}
					}
					return b.String()
				}), func(string) {
					count := 0
					for index, rule := range a.settings.FileTools {
						if rule.Merge != merge {
							continue
						}
						count++
						row(rule.Extension, filepath.Base(rule.Program), rule.Program, rule.Arguments, false, func() {
							iconButton("Edit", "Edit", editIcon, blocked, func() { editor.Set(&fileToolEditor{index: index, original: rule}) })
							iconButton("Delete", "Delete", trashIcon, blocked, func() {
								a.askConfirm(confirmRequest{title: "Delete", message: rule.Extension + " · " + rule.Program, confirmLabel: "Delete", destructive: true, run: func() {
									if index < len(a.settings.FileTools) && a.settings.FileTools[index] == rule {
										a.settings.FileTools = slices.Delete(slices.Clone(a.settings.FileTools), index, index+1)
										a.settingsChanged()
									}
								}})
							})
						})
					}
					if count == 0 {
						ui.Text(tr("No tools configured")).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
		ui.DynamicOn(editor.Get, func(draft *fileToolEditor) {
			if draft != nil {
				a.editFileTool(editor, draft)
			}
		})
	})
}

func (a *app) editFileTool(editor *ui.Signal[*fileToolEditor], draft *fileToolEditor) {
	window := ui.Current()
	extension := ui.NewSignal(draft.original.Extension)
	arguments := ui.NewSignal(draft.original.Arguments)
	program := ui.NewSignal(draft.original.Program)
	digest := draft.original.Digest
	problem := ui.NewSignal("")
	choosing := ui.NewSignal(false)
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		suffix := textInput(extension).Placeholder(tr("e.g. .txt"))
		recordedField(suffix.Element).Label(tr("File extension")).Style(s.Width(112))
		navButton(tr("Choose executable")).Disabled(choosing.Get).OnClick(handler(func() {
			options := mygo.OpenDialogOptions{Parent: a.window, Title: tr("Choose executable"), ButtonLabel: tr("Choose file")}
			choosing.Set(true)
			go func() {
				defer a.recoverBackground()
				paths, err := mygo.Dialog.Open(options)
				var path, sum string
				if err == nil && len(paths) == 1 {
					path, sum, err = inspectFileTool(paths[0])
				}
				window.Post(safeEvent0(func() {
					if !alive {
						return
					}
					choosing.Set(false)
					if errors.Is(err, context.Canceled) || err == nil && len(paths) == 0 {
						return
					}
					if err != nil || path == "" {
						problem.Set(tr(fileToolInvalid))
						return
					}
					program.Set(path)
					digest = sum
					problem.Set("")
				}))
			}()
		}))
		ui.Text(program.Get).Tooltip(program.Get).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	})
	args := textInput(arguments)
	recordedField(args.Element).Label(tr("Arguments")).Style(s.Width(s.Fill))
	settingsNote(fileToolDefaultArguments(draft.original.Merge)+"   ·   --wait  --diff  --merge  --output  -o  -d  -m  -w  --readonly", 1)
	ui.Text(problem.Get).Style(s.TextColor(s.Palette.Danger))
	ui.Row().Style(s.Gap(8)).Children(func() {
		navPrimaryButton(tr("Save")).Disabled(choosing.Get).OnClick(handler(func() {
			rule := fileToolRule{Merge: draft.original.Merge, Extension: fileToolExtension(extension.Peek()), Program: program.Peek(), Digest: digest, Arguments: strings.TrimSpace(arguments.Peek())}
			next, ok := updatedFileTools(a.settings.FileTools, draft.index, rule)
			if !ok || draft.index >= 0 && a.settings.FileTools[draft.index] != draft.original {
				problem.Set(tr(fileToolBadRule))
				return
			}
			a.settings.FileTools = next
			a.settingsChanged()
			editor.Set(nil)
		}))
		navButton(tr("Cancel")).OnClick(handler(func() { editor.Set(nil) }))
	})
}
