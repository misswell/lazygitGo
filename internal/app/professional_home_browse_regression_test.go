package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalBrowseRegressionApp(t *testing.T) (*app, *ui.Tester, *updates, *recordedOpener) {
	t.Helper()
	opener := &recordedOpener{notRepository: true}
	a := newApp(opener)
	a.state = stateEmpty
	updated := newUpdates()
	a.update = updated.update
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	openHomeOpenPathForm(t, tt)
	return a, tt, updated, opener
}

func TestProfessionalBrowseCancelKeepsPathAndDoesNotOpen(t *testing.T) {
	a, tt, updated, opener := professionalBrowseRegressionApp(t)
	original := t.TempDir()
	a.path = original
	redraw()
	tt.Frame()
	started, release := holdRepositoryFolderDialog(t)
	if err := tt.Click("Browse folder"); err != nil {
		t.Fatal(err)
	}
	options := <-started
	if !options.Directory || options.DefaultPath != original {
		t.Fatalf("folder dialog options: %+v", options)
	}
	updated.flushPending()
	release <- nil
	updated.waitForUpdate(t)
	redraw()
	tt.Frame()
	if a.path != original || a.state != stateEmpty || len(opener.opened) != 0 {
		t.Fatalf("cancel changed picker: path=%q state=%v opened=%v", a.path, a.state, opener.opened)
	}
}

func TestProfessionalBrowseIgnoresResultAfterManagerReopens(t *testing.T) {
	a, tt, updated, opener := professionalBrowseRegressionApp(t)
	a.path = ""
	started, release := holdRepositoryFolderDialog(t)
	if err := tt.Click("Browse folder"); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	openHomeOpenPathForm(t, tt)
	updated.flushPending()
	release <- []string{t.TempDir()}
	updated.waitForUpdate(t)
	redraw()
	tt.Frame()
	if a.path != "" || a.state != stateEmpty || len(opener.opened) != 0 {
		t.Fatalf("old picker changed reopened form: path=%q state=%v opened=%v", a.path, a.state, opener.opened)
	}
}

func TestProfessionalBrowseDoesNotReplaceEditedPath(t *testing.T) {
	a, tt, updated, opener := professionalBrowseRegressionApp(t)
	initial := t.TempDir()
	a.path = initial
	redraw()
	tt.Frame()
	started, release := holdRepositoryFolderDialog(t)
	if err := tt.Click("Browse folder"); err != nil {
		t.Fatal(err)
	}
	<-started
	changed := t.TempDir()
	if err := tt.Click("Folder path"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(changed)
	redraw()
	tt.Frame()
	updated.flushPending()
	release <- []string{t.TempDir()}
	updated.waitForUpdate(t)
	redraw()
	tt.Frame()
	if a.path != changed || a.state != stateEmpty || len(opener.opened) != 0 {
		t.Fatalf("old picker replaced edited path: path=%q state=%v opened=%v", a.path, a.state, opener.opened)
	}
}

func TestProfessionalBrowseDoesNotUseRemoteAddressAsLocalDefault(t *testing.T) {
	a, tt, updated, opener := professionalBrowseRegressionApp(t)
	a.path = "ssh://example.test/srv/repo"
	redraw()
	tt.Frame()
	started, release := holdRepositoryFolderDialog(t)
	if err := tt.Click("Browse folder"); err != nil {
		t.Fatal(err)
	}
	options := <-started
	if options.DefaultPath != "" {
		t.Fatalf("remote address used as local default: %q", options.DefaultPath)
	}
	updated.flushPending()
	release <- nil
	updated.waitForUpdate(t)
	redraw()
	tt.Frame()
	if a.path != "ssh://example.test/srv/repo" || a.state != stateEmpty || len(opener.opened) != 0 {
		t.Fatalf("cancel changed remote path: path=%q state=%v opened=%v", a.path, a.state, opener.opened)
	}
}
