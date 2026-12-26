package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalScheduleActionsFitLongPaths(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for _, viewport := range []struct {
			name  string
			width float32
		}{{"wide", 1440}, {"compact", 1024}, {"narrow", 600}} {
			t.Run(language+"/"+viewport.name, func(t *testing.T) {
				before := currentLanguage
				currentLanguage = language
				t.Cleanup(func() { currentLanguage = before })
				repo := filepath.Join(t.TempDir(), strings.Repeat("long-repository-name-", 5))
				if err := os.MkdirAll(repo, 0o700); err != nil {
					t.Fatal(err)
				}
				a := newApp(fakeOpener{})
				a.pathUserData = t.TempDir()
				tt := ui.NewTester(func() { newUI(); a.professionalSchedulePage() }, viewport.width, 900)
				t.Cleanup(tt.Close)
				tt.Frame()
				manager := professionalScheduleManagerFor(a)
				task, err := manager.addTask(professionalScheduleTask{
					Kind: professionalScheduleKindUpdate, Name: "Review", Repository: repo,
					Triggers: []string{"09:00"}, Strategy: professionalScheduleStrategySyncOnly,
				})
				if err != nil || task.Enabled {
					t.Fatalf("disabled task setup: %+v, %v", task, err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if viewport.width < 1300 {
					header, ok := tt.Find(tr("Name"))
					if !ok {
						t.Fatal("task header missing")
					}
					tt.Scroll(ui.Point{X: 200, Y: header.Y + header.H/2}, 2000, 0)
					redraw()
					tt.Frame()
					finishFrames(tt)
				}
				for _, label := range []string{"Start scheduled task %s", "Stop scheduled task %s", "Delete scheduled task %s"} {
					info, ok := tt.AccessByRole(ui.RoleButton, trf(label, "Review"))
					if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > viewport.width {
						t.Fatalf("task action %q is not visible: %+v", label, info)
					}
				}
				if err := tt.Click(trf("Delete scheduled task %s", "Review")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if err := tt.Click(trf("Cancel deleting scheduled task %s", "Review")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if len(manager.tasksSnapshot()) != 1 || manager.tasksSnapshot()[0].Enabled {
					t.Fatal("cancel changed or started the task")
				}
				if err := tt.Click(trf("Delete scheduled task %s", "Review")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if err := tt.Click(trf("Confirm delete scheduled task %s", "Review")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if len(manager.tasksSnapshot()) != 0 {
					t.Fatal("confirmed task deletion did not complete")
				}
			})
		}
	}
}

func TestProfessionalScheduleListAndFormResponsive(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for _, width := range []float32{1440, 600} {
			t.Run(language+"/"+map[float32]string{1440: "wide", 600: "narrow"}[width], func(t *testing.T) {
				before := currentLanguage
				currentLanguage = language
				t.Cleanup(func() { currentLanguage = before })
				a := newApp(fakeOpener{})
				a.pathUserData = t.TempDir()
				tt := ui.NewTester(func() { newUI(); a.professionalSchedulePage() }, width, 900)
				t.Cleanup(tt.Close)
				tt.Frame()
				finishFrames(tt)
				name, ok := tt.Find(tr("Name"))
				if !ok {
					t.Fatal("task name header missing")
				}
				actions, ok := tt.Find(tr("Actions"))
				if !ok || name.Y != actions.Y {
					t.Fatalf("table headings are not on one line: name=%+v actions=%+v", name, actions)
				}
				if width < 1000 {
					tt.Scroll(ui.Point{X: 200, Y: name.Y + name.H/2}, 2000, 0)
					tt.Frame()
					finishFrames(tt)
					actions, ok = tt.Find(tr("Actions"))
					if !ok || actions.X < 0 || actions.X+actions.W > width {
						t.Fatalf("horizontal scroll did not expose Actions: %+v", actions)
					}
				}
				if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Task name")); ok {
					t.Fatal("form visible before New")
				}
				if err := tt.Click(tr("New scheduled task")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				for _, label := range []string{"Task name", "Repository path", "Trigger times"} {
					field, ok := tt.AccessByRole(ui.RoleTextField, tr(label))
					if !ok || field.Offscreen || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > width {
						t.Fatalf("%s is not usable: %+v", label, field)
					}
				}
				tt.Scroll(ui.Point{X: width - 30, Y: 700}, 0, 1800)
				redraw()
				tt.Frame()
				finishFrames(tt)
				if err := tt.Click(tr("Cancel")); err != nil {
					t.Fatal(err)
				}
				redraw()
				tt.Frame()
				finishFrames(tt)
				if !tt.HasText(tr("Task list")) || len(professionalScheduleManagerFor(a).tasksSnapshot()) != 0 {
					t.Fatal("Cancel did not return to the unchanged list")
				}
				if width == 600 {
					manager := professionalScheduleManagerFor(a)
					task, err := manager.addTask(professionalScheduleTask{
						Kind: professionalScheduleKindUpdate, Name: "Review", Repository: t.TempDir(),
						Triggers: []string{"09:00"}, Strategy: professionalScheduleStrategySyncOnly,
					})
					if err != nil || task.Enabled {
						t.Fatalf("disabled task setup: %+v %v", task, err)
					}
					tt.Scroll(ui.Point{X: width - 30, Y: 400}, 0, -1800)
					redraw()
					tt.Frame()
					finishFrames(tt)
					header, ok := tt.Find(tr("Name"))
					if !ok {
						t.Fatal("task header missing")
					}
					tt.Scroll(ui.Point{X: 200, Y: header.Y + header.H/2}, 2000, 0)
					redraw()
					tt.Frame()
					finishFrames(tt)
					for _, label := range []string{"Start scheduled task %s", "Stop scheduled task %s", "Delete scheduled task %s"} {
						button, ok := tt.AccessByRole(ui.RoleButton, trf(label, "Review"))
						if !ok || button.Offscreen {
							t.Fatalf("action %s is not reachable: %+v", label, button)
						}
					}
					if err := tt.Click(trf("Delete scheduled task %s", "Review")); err != nil {
						t.Fatal(err)
					}
					redraw()
					tt.Frame()
					finishFrames(tt)
					if err := tt.Click(trf("Cancel deleting scheduled task %s", "Review")); err != nil {
						t.Fatal(err)
					}
					redraw()
					tt.Frame()
					finishFrames(tt)
					if len(manager.tasksSnapshot()) != 1 || manager.tasksSnapshot()[0].Enabled {
						t.Fatal("cancel changed or started the task")
					}
				}
			})
		}
	}
}

func TestProfessionalTableCompareOrderAndNarrowFields(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			before := currentLanguage
			currentLanguage = language
			t.Cleanup(func() { currentLanguage = before })
			a := newApp(fakeOpener{})
			tt := ui.NewTester(func() { newUI(); a.professionalTableComparePage() }, 600, 900)
			t.Cleanup(tt.Close)
			tt.Frame()
			finishFrames(tt)
			options, ok := tt.Find(tr("Difference settings"))
			if !ok {
				t.Fatal("difference settings missing")
			}
			files, ok := tt.Find(tr("Source and target files"))
			if !ok || options.Y >= files.Y {
				t.Fatalf("settings must precede files: settings=%+v files=%+v", options, files)
			}
			for _, label := range []string{"Source file path", "Target file path"} {
				field, ok := tt.AccessByRole(ui.RoleTextField, tr(label))
				if !ok || field.Offscreen || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > 600 {
					t.Fatalf("%s is not usable: %+v", label, field)
				}
			}
			for _, label := range []string{"Choose source file", "Choose target file", "Compare tables"} {
				button, ok := tt.AccessByRole(ui.RoleButton, tr(label))
				if !ok || button.Disabled || button.Offscreen {
					t.Fatalf("%s is not available: %+v", label, button)
				}
			}
			if err := tt.Click(tr("Compare tables")); err != nil {
				t.Fatal(err)
			}
			redraw()
			tt.Frame()
			finishFrames(tt)
			if !tt.HasText(tr("Choose a source file and a target file.")) {
				t.Fatal("comparison no longer validates both paths")
			}
		})
	}
}
