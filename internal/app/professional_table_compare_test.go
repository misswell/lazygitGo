package app

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func parityTableWriteFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func parityTableWriteZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip %s: %v", filepath.Base(path), err)
	}
	writer := zip.NewWriter(file)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			_ = writer.Close()
			_ = file.Close()
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			_ = writer.Close()
			_ = file.Close()
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		_ = file.Close()
		t.Fatalf("close zip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}
}

func parityTablePageTester(t *testing.T, a *app) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		newUI()
		a.professionalTableComparePage()
	}, 1440, 1400)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt
}

func parityTableWait(t *testing.T, tt *ui.Tester, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		redraw()
		tt.Frame()
		if condition() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func parityTableReceive(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func parityTableFailure(t *testing.T, problem tableCompareProblem, kind tableCompareProblemKind, context string) {
	t.Helper()
	if problem.Kind != kind {
		t.Fatalf("%s problem = %d, want %d", context, problem.Kind, kind)
	}
}

func parityTableLoad(t *testing.T, path string) *tableCompareTable {
	t.Helper()
	table, problem := loadTableCompareTable(context.Background(), path)
	if problem.Kind != tableCompareProblemNone {
		t.Fatalf("load %s: problem %d", filepath.Base(path), problem.Kind)
	}
	return table
}

func TestParityTableCompareHomeButtonAndFallback(t *testing.T) {
	a := newApp(fakeOpener{})
	a.state = stateEmpty
	a.update = newUpdates().update
	var gotID, gotTitle string
	var gotRender func(*app)
	a.openUtilityTab = func(id, title string, render func(*app)) {
		gotID, gotTitle, gotRender = id, title, render
	}
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	button, ok := tt.AccessByRole(ui.RoleButton, "Table compare")
	if !ok || button.Disabled {
		t.Fatalf("Table compare home action = found %v, disabled %v", ok, button.Disabled)
	}
	if err := tt.Click("Table compare"); err != nil {
		t.Fatalf("click Table compare: %v", err)
	}
	redraw()
	tt.Frame()
	if gotID != "table-compare" || gotTitle != tr("Table compare") || gotRender == nil {
		t.Fatalf("utility tab callback = id %q title %q render %v", gotID, gotTitle, gotRender != nil)
	}

	pageTT := ui.NewTester(func() {
		newUI()
		gotRender(a)
	}, 1440, 1400)
	if !pageTT.HasText("Source and target files") || !pageTT.HasText("Difference settings") {
		t.Fatal("the home callback did not render the table compare page")
	}
	pageTT.Close()

	fallback, fallbackTT, _ := recentTester(t)
	fallback.openUtilityTab = nil
	redraw()
	fallbackTT.Frame()
	finishFrames(fallbackTT)
	disabled, found := fallbackTT.AccessByRole(ui.RoleButton, "Table compare")
	if !found || !disabled.Disabled {
		t.Fatalf("unavailable Table compare action = found %v, disabled %v", found, disabled.Disabled)
	}
	if disabled.Description != tr("Table compare is unavailable in this window.") {
		t.Fatalf("unavailable Table compare description = %q", disabled.Description)
	}
}

func TestParityTableComparePageValidationAndReturn(t *testing.T) {
	a := newApp(fakeOpener{})
	tt := parityTablePageTester(t, a)
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	target := filepath.Join(dir, "target.txt")

	for _, label := range []string{"Table compare", "Source and target files", "Difference settings", "Compare", "Compare tables", "Back"} {
		_, found := tt.AccessByRole(ui.RoleButton, label)
		if !tt.HasText(label) && !found {
			t.Fatalf("page is missing %q", label)
		}
	}
	for _, label := range []string{"Source file path", "Target file path", "Key columns (optional)"} {
		if _, ok := tt.AccessByRole(ui.RoleTextField, label); !ok {
			t.Fatalf("page is missing text field %q", label)
		}
	}
	for _, label := range []string{
		"First row contains column names", "Ignore empty rows", "Trim surrounding whitespace",
		"Ignore case", "Show unchanged rows", "Prefer target values",
	} {
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, label); !ok {
			t.Fatalf("page is missing checkbox %q", label)
		}
	}
	export, ok := tt.AccessByRole(ui.RoleButton, "Export copy")
	if !ok || !export.Disabled {
		t.Fatalf("export before comparison = found %v, disabled %v", ok, export.Disabled)
	}

	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("click Compare tables: %v", err)
	}
	parityTableWait(t, tt, "missing both files", func() bool {
		return tt.HasText("Choose a source file and a target file.")
	})

	if err := tt.Click("Source file path"); err != nil {
		t.Fatalf("focus source path: %v", err)
	}
	tt.Type(source)
	if info, ok := tt.AccessByRole(ui.RoleTextField, "Source file path"); !ok || info.Value != source {
		t.Fatalf("source field value = %q, found %v", info.Value, ok)
	}
	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("click Compare tables with source only: %v", err)
	}
	parityTableWait(t, tt, "missing target file", func() bool {
		return tt.HasText("Choose a target file path.")
	})

	if err := tt.Click("Source file path"); err != nil {
		t.Fatalf("focus source path to clear: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if err := tt.Click("Target file path"); err != nil {
		t.Fatalf("focus target path: %v", err)
	}
	tt.Type(target)
	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("click Compare tables with target only: %v", err)
	}
	parityTableWait(t, tt, "missing source file", func() bool {
		return tt.HasText("Choose a source file path.")
	})

	if err := tt.Click("Source file path"); err != nil {
		t.Fatalf("focus source path for unsupported input: %v", err)
	}
	tt.Type(source)
	redraw()
	tt.Frame()
	if tt.HasText("Choose a source file path.") {
		t.Fatal("editing an input did not clear the previous comparison problem")
	}
	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("click Compare tables for unsupported input: %v", err)
	}
	parityTableWait(t, tt, "unsupported file type", func() bool {
		return tt.HasText("Unsupported file type. Choose a CSV, TSV, or XLSX file.")
	})

	if err := tt.Click("Back"); err != nil {
		t.Fatalf("click Back without a tab hook: %v", err)
	}
	parityTableWait(t, tt, "return unavailable", func() bool {
		return tt.HasText("Return is unavailable in this window.")
	})
	homeCalls, closeCalls := 0, 0
	a.openHomeTab = func() { homeCalls++ }
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("click Back with home hook: %v", err)
	}
	redraw()
	tt.Frame()
	if homeCalls != 1 {
		t.Fatalf("home fallback calls = %d, want 1", homeCalls)
	}
	a.closeTab = func() { closeCalls++ }
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("click Back with close hook: %v", err)
	}
	redraw()
	tt.Frame()
	if closeCalls != 1 || homeCalls != 1 {
		t.Fatalf("close calls = %d, home calls = %d; want 1 and 1", closeCalls, homeCalls)
	}
}

func TestParityTableComparePageRealFilesCompareExport(t *testing.T) {
	dir := t.TempDir()
	source := parityTableWriteFile(t, dir, "source.csv",
		"name,value\nSame,same-value\nAlpha,source-value\nOnly Source,source-only\n")
	target := parityTableWriteFile(t, dir, "target.csv",
		"name,value\nSame,same-value\nAlpha,target-value\nOnly Target,target-only\n")
	sourceBefore, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	targetBefore, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	targetInfo, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	exported := filepath.Join(dir, "merged.xlsx")

	oldChoose, oldSave := chooseTableCompareFile, chooseTableCompareSavePath
	t.Cleanup(func() {
		chooseTableCompareFile = oldChoose
		chooseTableCompareSavePath = oldSave
	})
	var picks atomic.Int32
	openOptions := make(chan mygo.OpenDialogOptions, 2)
	chooseTableCompareFile = func(options mygo.OpenDialogOptions) ([]string, error) {
		openOptions <- options
		switch picks.Add(1) {
		case 1:
			return []string{source}, nil
		case 2:
			return []string{target}, nil
		default:
			return nil, errors.New("unexpected file request")
		}
	}
	saveOptions := make(chan mygo.SaveDialogOptions, 1)
	chooseTableCompareSavePath = func(options mygo.SaveDialogOptions) (string, error) {
		saveOptions <- options
		return exported, nil
	}

	a := newApp(fakeOpener{})
	tt := parityTablePageTester(t, a)
	if err := tt.Click("Choose source file"); err != nil {
		t.Fatalf("click Choose source file: %v", err)
	}
	parityTableWait(t, tt, "source path selection", func() bool {
		info, ok := tt.AccessByRole(ui.RoleTextField, "Source file path")
		return ok && info.Value == source
	})
	gotOpen := <-openOptions
	if gotOpen.Title != tr("Choose source table") || gotOpen.ButtonLabel != tr("Choose file") ||
		len(gotOpen.Filters) != 1 || !reflect.DeepEqual(gotOpen.Filters[0].Extensions, []string{"csv", "tsv", "xlsx"}) {
		t.Fatalf("source chooser options = %+v", gotOpen)
	}

	if err := tt.Click("Choose target file"); err != nil {
		t.Fatalf("click Choose target file: %v", err)
	}
	parityTableWait(t, tt, "target path selection", func() bool {
		info, ok := tt.AccessByRole(ui.RoleTextField, "Target file path")
		return ok && info.Value == target
	})
	gotOpen = <-openOptions
	if gotOpen.Title != tr("Choose target table") || len(gotOpen.Filters) != 1 ||
		!reflect.DeepEqual(gotOpen.Filters[0].Extensions, []string{"csv", "tsv", "xlsx"}) {
		t.Fatalf("target chooser options = %+v", gotOpen)
	}

	if err := tt.Click("Key columns (optional)"); err != nil {
		t.Fatalf("focus Key columns: %v", err)
	}
	tt.Type("name")
	if info, ok := tt.AccessByRole(ui.RoleTextField, "Key columns (optional)"); !ok || info.Value != "name" {
		t.Fatalf("key columns value = %q, found %v", info.Value, ok)
	}

	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("click Compare tables: %v", err)
	}
	parityTableWait(t, tt, "comparison result", func() bool {
		return tt.HasText("Comparison result")
	})
	for _, want := range []string{
		"4 aligned rows · 1 changed · 1 only in source · 1 only in target",
		"5 cell differences · 0 column header differences",
		"Source: 3 rows, 2 columns · Target: 3 rows, 2 columns",
		"same-value", "source-value", "target-value", "Only Source", "Only Target",
		"Source column · name", "Target column · value", "Different", "Same",
		"Only in source", "Only in target",
	} {
		if !tt.HasText(want) {
			t.Errorf("comparison result is missing %q", want)
		}
	}
	exportInfo, ok := tt.AccessByRole(ui.RoleButton, "Export copy")
	if !ok || exportInfo.Disabled {
		t.Fatalf("export after comparison = found %v, disabled %v", ok, exportInfo.Disabled)
	}

	if err := tt.Click("Show unchanged rows"); err != nil {
		t.Fatalf("toggle Show unchanged rows: %v", err)
	}
	parityTableWait(t, tt, "unchanged rows hidden", func() bool {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, "Show unchanged rows")
		return ok && !info.Checked && !tt.HasText("same-value")
	})
	if !tt.HasText("source-value") || !tt.HasText("target-value") {
		t.Fatal("hiding unchanged rows also hid changed rows")
	}

	if err := tt.Click("Prefer target values"); err != nil {
		t.Fatalf("toggle Prefer target values: %v", err)
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "Prefer target values"); !ok || !info.Checked {
		t.Fatalf("Prefer target values checkbox = found %v, checked %v", ok, info.Checked)
	}

	if err := tt.Click("Export copy"); err != nil {
		t.Fatalf("click Export copy: %v", err)
	}
	parityTableWait(t, tt, "merged copy exported", func() bool {
		return tt.HasText("Merged copy exported") && tt.HasText(exported)
	})
	gotSave := <-saveOptions
	if gotSave.Title != tr("Save merged copy") || gotSave.ButtonLabel != tr("Save") ||
		filepath.Base(gotSave.DefaultPath) != "source-merged.csv" ||
		len(gotSave.Filters) != 1 || !reflect.DeepEqual(gotSave.Filters[0].Extensions, []string{"csv", "tsv", "xlsx"}) {
		t.Fatalf("save chooser options = %+v", gotSave)
	}
	if !tt.HasText("The source and target files were not changed.") {
		t.Fatal("export confirmation does not state that originals were not changed")
	}

	got, problem := loadTableCompareTable(context.Background(), exported)
	if problem.Kind != tableCompareProblemNone {
		t.Fatalf("reload exported XLSX: problem %d", problem.Kind)
	}
	wantRows := [][]string{
		{"name", "value"},
		{"Same", "same-value"},
		{"Alpha", "target-value"},
		{"Only Source", "source-only"},
		{"Only Target", "target-only"},
	}
	if !reflect.DeepEqual(got.Rows, wantRows) {
		t.Fatalf("exported XLSX rows = %v, want %v", got.Rows, wantRows)
	}

	afterSource, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	afterTarget, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	afterSourceInfo, _ := os.Stat(source)
	afterTargetInfo, _ := os.Stat(target)
	if !bytes.Equal(sourceBefore, afterSource) || !bytes.Equal(targetBefore, afterTarget) {
		t.Fatal("comparison or export changed an original file")
	}
	if sourceInfo.Mode() != afterSourceInfo.Mode() || targetInfo.Mode() != afterTargetInfo.Mode() {
		t.Fatal("comparison or export changed an original file mode")
	}
}

func TestParityTableCompareParserAndComparison(t *testing.T) {
	t.Run("CSV and TSV parsing", func(t *testing.T) {
		dir := t.TempDir()
		csvPath := filepath.Join(dir, "source.csv")
		content := append([]byte{0xef, 0xbb, 0xbf}, []byte("name,score,note\r\nAlice,1,\"a,b\"\r\nBob,2,\"line1\nline2\"\r\n,,\r\n")...)
		if err := os.WriteFile(csvPath, content, 0o644); err != nil {
			t.Fatal(err)
		}
		table := parityTableLoad(t, csvPath)
		want := [][]string{
			{"name", "score", "note"},
			{"Alice", "1", "a,b"},
			{"Bob", "2", "line1\nline2"},
			{"", "", ""},
		}
		if !reflect.DeepEqual(table.Rows, want) || table.MaxColumns != 3 {
			t.Fatalf("CSV rows = %#v, columns = %d", table.Rows, table.MaxColumns)
		}

		tsvPath := filepath.Join(dir, "source.TSV")
		tsv := "h1\th2\n\"a\tb\"\t\"say \"\"hi\"\"\"\n"
		if err := os.WriteFile(tsvPath, []byte(tsv), 0o644); err != nil {
			t.Fatal(err)
		}
		tsvTable := parityTableLoad(t, tsvPath)
		if tsvTable.Format != tableCompareFormatTSV ||
			!reflect.DeepEqual(tsvTable.Rows, [][]string{{"h1", "h2"}, {"a\tb", `say "hi"`}}) {
			t.Fatalf("TSV parse = format %d rows %#v", tsvTable.Format, tsvTable.Rows)
		}

		broken := parityTableWriteFile(t, dir, "broken.csv", "a,b\n1,\"broken\n")
		_, problem := loadTableCompareTable(context.Background(), broken)
		if problem.Kind != tableCompareCSVParse || problem.Row != 2 || problem.Column <= 0 {
			t.Fatalf("broken CSV problem = %+v", problem)
		}
	})

	t.Run("comparison and header differences", func(t *testing.T) {
		dir := t.TempDir()
		source := parityTableWriteFile(t, dir, "source.csv",
			"name,score,note\nAlice,1,\"a,b\"\nBob,2,\"line1\nline2\"\n,,\n")
		target := parityTableWriteFile(t, dir, "target.csv",
			"name,score,note,extra\nAlice,2,\"a,b\",new\nCara,4,x,z\n")
		sourceTable := parityTableLoad(t, source)
		targetTable := parityTableLoad(t, target)
		options := tableCompareOptions{FirstRowHeader: true, IgnoreEmptyRows: true}
		report, problem := compareTableCompareTables(context.Background(), sourceTable, targetTable, options)
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("compare problem = %d", problem.Kind)
		}
		if report.Summary.Rows != 2 || report.Summary.Changed != 2 ||
			report.Summary.OnlySource != 0 || report.Summary.OnlyTarget != 0 ||
			report.Summary.CellDifferences != 6 || report.Summary.HeaderDifferences != 1 {
			t.Fatalf("summary = %+v", report.Summary)
		}
		if report.MaxColumns != 4 || report.SourceRowCount != 2 || report.TargetRowCount != 2 ||
			report.SourceColCount != 3 || report.TargetColCount != 4 {
			t.Fatalf("report dimensions = max %d source %dx%d target %dx%d",
				report.MaxColumns, report.SourceRowCount, report.SourceColCount, report.TargetRowCount, report.TargetColCount)
		}
		if len(report.Columns) != 4 || !report.Columns[3].HeaderDiffers ||
			report.Columns[3].SourceHeader != "" || report.Columns[3].TargetHeader != "extra" {
			t.Fatalf("columns = %#v", report.Columns)
		}
		first := report.Rows[0]
		if first.SourceRow != 2 || first.TargetRow != 2 || first.Status != tableCompareChanged ||
			first.CellDiffs != 2 || first.Changed[0] || !first.Changed[1] || first.Changed[2] || !first.Changed[3] {
			t.Fatalf("first compared row = %+v", first)
		}
		second := report.Rows[1]
		if second.Status != tableCompareChanged || second.SourceRow != 3 || second.TargetRow != 3 ||
			second.CellDiffs != 4 {
			t.Fatalf("second compared row = %+v", second)
		}
		if rows := tableCompareVisibleRows(report, false); len(rows) != 2 {
			t.Fatalf("visible changed rows = %d, want 2", len(rows))
		}
	})

	t.Run("options for normalization and unchanged rows", func(t *testing.T) {
		source := &tableCompareTable{
			Format: tableCompareFormatCSV,
			Rows: [][]string{
				{" Name ", " Value "},
				{" Foo ", "BAR"},
				{"   ", "\t"},
				{"Tail", "Keep"},
			},
			MaxColumns: 2,
		}
		target := &tableCompareTable{
			Format: tableCompareFormatCSV,
			Rows: [][]string{
				{"name", "value"},
				{"foo", "bar"},
			},
			MaxColumns: 2,
		}
		normalized := tableCompareOptions{
			FirstRowHeader: true, IgnoreCase: true, TrimSpace: true, IgnoreEmptyRows: true,
		}
		report, problem := compareTableCompareTables(context.Background(), source, target, normalized)
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("normalized compare problem = %d", problem.Kind)
		}
		if report.Summary.Rows != 2 || report.Summary.Unchanged != 1 ||
			report.Summary.OnlySource != 1 || report.Summary.CellDifferences != 2 ||
			report.Summary.HeaderDifferences != 0 {
			t.Fatalf("normalized summary = %+v", report.Summary)
		}
		if got := tableCompareVisibleRows(report, false); len(got) != 1 || got[0].Status != tableCompareOnlySource {
			t.Fatalf("visible changed rows = %+v", got)
		}
		merged := tableCompareMergedRows(report, false)
		if !reflect.DeepEqual(merged, [][]string{{" Name ", " Value "}, {" Foo ", "BAR"}, {"Tail", "Keep"}}) {
			t.Fatalf("normalized merged rows = %#v", merged)
		}

		strict := tableCompareOptions{FirstRowHeader: true, IgnoreEmptyRows: true}
		strictReport, problem := compareTableCompareTables(context.Background(), source, target, strict)
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("strict compare problem = %d", problem.Kind)
		}
		if strictReport.Summary.Changed != 1 || strictReport.Rows[0].CellDiffs != 2 ||
			strictReport.Summary.HeaderDifferences != 2 {
			t.Fatalf("strict summary = %+v, first = %+v", strictReport.Summary, strictReport.Rows[0])
		}
	})

	t.Run("key columns", func(t *testing.T) {
		source := &tableCompareTable{
			Format: tableCompareFormatCSV,
			Rows: [][]string{
				{"id", "name"},
				{"2", "B"},
				{"1", "A"},
				{"3", "C"},
				{"5", "S"},
			},
			MaxColumns: 2,
		}
		target := &tableCompareTable{
			Format: tableCompareFormatCSV,
			Rows: [][]string{
				{"ID", "Name"},
				{"1", "a"},
				{"3", "c"},
				{"4", "T"},
				{"2", "b"},
			},
			MaxColumns: 2,
		}
		options := tableCompareOptions{
			FirstRowHeader: true, KeyColumns: "id", IgnoreCase: true, TrimSpace: true, IgnoreEmptyRows: true,
		}
		report, problem := compareTableCompareTables(context.Background(), source, target, options)
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("keyed compare problem = %d", problem.Kind)
		}
		if report.Summary.Rows != 5 || report.Summary.Unchanged != 3 ||
			report.Summary.OnlySource != 1 || report.Summary.OnlyTarget != 1 ||
			report.Summary.CellDifferences != 4 || report.Summary.HeaderDifferences != 0 {
			t.Fatalf("keyed summary = %+v", report.Summary)
		}
		wantKeys := [][2]int{{2, 5}, {3, 2}, {4, 3}, {5, 0}, {0, 4}}
		wantStatus := []tableCompareStatus{
			tableCompareSame, tableCompareSame, tableCompareSame,
			tableCompareOnlySource, tableCompareOnlyTarget,
		}
		for index, row := range report.Rows {
			if row.SourceRow != wantKeys[index][0] || row.TargetRow != wantKeys[index][1] ||
				row.Status != wantStatus[index] {
				t.Fatalf("row %d = source %d target %d status %d", index, row.SourceRow, row.TargetRow, row.Status)
			}
		}

		numericSource := &tableCompareTable{
			Format:     tableCompareFormatCSV,
			Rows:       [][]string{{"10", "x"}, {"2", "y"}},
			MaxColumns: 2,
		}
		numericTarget := &tableCompareTable{
			Format:     tableCompareFormatCSV,
			Rows:       [][]string{{"2", "Y"}, {"10", "X"}, {"3", "z"}},
			MaxColumns: 2,
		}
		numericReport, problem := compareTableCompareTables(context.Background(), numericSource, numericTarget,
			tableCompareOptions{KeyColumns: "1", IgnoreCase: true, IgnoreEmptyRows: true})
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("numeric key compare problem = %d", problem.Kind)
		}
		if numericReport.Summary.Rows != 3 || numericReport.Summary.Unchanged != 2 ||
			numericReport.Summary.OnlyTarget != 1 ||
			numericReport.Rows[0].TargetRow != 2 || numericReport.Rows[1].TargetRow != 1 ||
			numericReport.Rows[2].Status != tableCompareOnlyTarget {
			t.Fatalf("numeric key report = %+v", numericReport.Rows)
		}

		twoSource := &tableCompareTable{Rows: [][]string{{"a", "b"}}, MaxColumns: 2}
		twoTarget := &tableCompareTable{Rows: [][]string{{"a", "b", "c"}}, MaxColumns: 3}
		threeSource := &tableCompareTable{Rows: [][]string{{"a", "b", "c"}}, MaxColumns: 3}
		headerSource := &tableCompareTable{Rows: [][]string{{"other", "name"}}, MaxColumns: 2}
		headerTarget := &tableCompareTable{Rows: [][]string{{"id", "name"}}, MaxColumns: 2}
		otherTarget := &tableCompareTable{Rows: [][]string{{"other", "name"}}, MaxColumns: 2}
		headerSourceMatch := &tableCompareTable{Rows: [][]string{{"id", "name"}}, MaxColumns: 2}
		cases := []struct {
			name    string
			source  *tableCompareTable
			target  *tableCompareTable
			options tableCompareOptions
			kind    tableCompareProblemKind
			detail  string
			index   int
		}{
			{"empty token", twoSource, twoTarget, tableCompareOptions{KeyColumns: "1,,"}, tableCompareKeySpecInvalid, "", 0},
			{"too many tokens", twoSource, twoTarget, tableCompareOptions{
				KeyColumns: strings.Repeat("1,", tableCompareMaxKeyColumns) + "1",
			}, tableCompareKeySpecInvalid, "", 0},
			{"zero column", twoSource, twoTarget, tableCompareOptions{KeyColumns: "0"}, tableCompareKeySpecInvalid, "", 0},
			{"name without header", twoSource, twoTarget, tableCompareOptions{KeyColumns: "id"}, tableCompareKeySpecInvalid, "", 0},
			{"source range", twoSource, twoTarget, tableCompareOptions{KeyColumns: "3"}, tableCompareKeyOutOfRangeSource, "", 3},
			{"target range", threeSource, twoSource, tableCompareOptions{KeyColumns: "3"}, tableCompareKeyOutOfRangeTarget, "", 3},
			{"source name", headerSource, headerTarget, tableCompareOptions{FirstRowHeader: true, KeyColumns: "id"}, tableCompareKeyNotFoundSource, "id", 0},
			{"target name", headerSourceMatch, otherTarget, tableCompareOptions{FirstRowHeader: true, KeyColumns: "id"}, tableCompareKeyNotFoundTarget, "id", 0},
		}
		for _, test := range cases {
			_, problem := compareTableCompareTables(context.Background(), test.source, test.target, test.options)
			if problem.Kind != test.kind || problem.Detail != test.detail || problem.Index != test.index {
				t.Errorf("%s problem = %+v, want kind %d detail %q index %d",
					test.name, problem, test.kind, test.detail, test.index)
			}
		}

		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if report, problem := compareTableCompareTables(canceled, source, target, options); report != nil || problem.Kind != tableCompareProblemNone {
			t.Fatalf("canceled compare = report %v problem %+v", report != nil, problem)
		}
	})
}

func TestParityTableCompareInputLimits(t *testing.T) {
	dir := t.TempDir()

	missing := filepath.Join(dir, "missing.csv")
	_, problem := loadTableCompareTable(context.Background(), missing)
	parityTableFailure(t, problem, tableCompareFileNotFound, "missing file")

	folder := filepath.Join(dir, "folder.csv")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	_, problem = loadTableCompareTable(context.Background(), folder)
	parityTableFailure(t, problem, tableCompareFileIsDirectory, "directory as file")

	unsupported := parityTableWriteFile(t, dir, "table.json", "{}")
	_, problem = loadTableCompareTable(context.Background(), unsupported)
	parityTableFailure(t, problem, tableCompareUnsupportedType, "unsupported type")

	large := filepath.Join(dir, "large.csv")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(tableCompareFileLimitBytes + 1); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	_, problem = loadTableCompareTable(context.Background(), large)
	parityTableFailure(t, problem, tableCompareFileTooLarge, "oversized file")

	invalidUTF8 := filepath.Join(dir, "invalid-utf8.csv")
	if err := os.WriteFile(invalidUTF8, []byte{0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}
	_, problem = loadTableCompareTable(context.Background(), invalidUTF8)
	parityTableFailure(t, problem, tableCompareInvalidUTF8, "invalid UTF-8")

	control := parityTableWriteFile(t, dir, "control.csv", "a\n\x01\n")
	_, problem = loadTableCompareTable(context.Background(), control)
	parityTableFailure(t, problem, tableCompareInvalidControl, "control character")

	tooLongCell := parityTableWriteFile(t, dir, "long-cell.csv", strings.Repeat("a", tableCompareMaxCellBytes+1))
	_, problem = loadTableCompareTable(context.Background(), tooLongCell)
	parityTableFailure(t, problem, tableCompareCellTooLong, "long cell")

	tooManyColumns := parityTableWriteFile(t, dir, "columns.csv", strings.Repeat(",", tableCompareMaxColumns)+"\n")
	_, problem = loadTableCompareTable(context.Background(), tooManyColumns)
	parityTableFailure(t, problem, tableCompareTooManyColumns, "too many columns")

	tooManyRows := parityTableWriteFile(t, dir, "rows.csv", strings.Repeat("a\n", tableCompareMaxRows+1))
	_, problem = loadTableCompareTable(context.Background(), tooManyRows)
	parityTableFailure(t, problem, tableCompareTooManyRows, "too many rows")

	row := strings.Repeat(",", tableCompareMaxColumns-1) + "\n"
	rowsForCells := tableCompareMaxCells/tableCompareMaxColumns + 1
	tooManyCells := parityTableWriteFile(t, dir, "cells.csv", strings.Repeat(row, rowsForCells))
	_, problem = loadTableCompareTable(context.Background(), tooManyCells)
	parityTableFailure(t, problem, tableCompareTooManyCells, "too many cells")
}

func TestParityTableCompareXLSXWorkbook(t *testing.T) {
	dir := t.TempDir()

	t.Run("first sheet shared strings and cell types", func(t *testing.T) {
		path := filepath.Join(dir, "workbook.xlsx")
		parityTableWriteZip(t, path, map[string]string{
			"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
			"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
				`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
				`<sheets><sheet name="First" sheetId="1" r:id="rId1"/><sheet name="Second" sheetId="2" r:id="rId2"/></sheets>` +
				`</workbook>`,
			"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/first.xml"/>` +
				`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="/xl/worksheets/second.xml"/>` +
				`</Relationships>`,
			"xl/sharedStrings.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="3" uniqueCount="3">` +
				`<si><t>Name</t></si>` +
				`<si><r><t>Rich </t></r><r><t>Text</t></r><rPh sb="0" eb="1"><t>PHONETIC</t></rPh></si>` +
				`<si><t xml:space="preserve">  kept  </t></si>` +
				`</sst>`,
			"xl/worksheets/first.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
				`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>` +
				`<row r="2"><c r="A2" t="inlineStr"><is><r><t>inline </t></r><r><t>Text</t></r></is></c><c r="B2" t="s"><v>2</v></c></row>` +
				`<row r="3"><c r="A3"><v>42</v></c><c r="B3" t="b"><v>1</v></c><c r="C3" t="str"><v>cached</v></c></row>` +
				`</sheetData></worksheet>`,
			"xl/worksheets/second.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
				`<row r="1"><c r="A1" t="inlineStr"><is><t>SecondOnly</t></is></c></row>` +
				`</sheetData></worksheet>`,
		})
		table := parityTableLoad(t, path)
		if table.Format != tableCompareFormatXLSX || len(table.Rows) != 3 || table.MaxColumns != 3 {
			t.Fatalf("workbook = format %d rows %d columns %d", table.Format, len(table.Rows), table.MaxColumns)
		}
		checks := []struct {
			row, column int
			want        string
		}{
			{0, 0, "Name"}, {0, 1, "Rich Text"},
			{1, 0, "inline Text"}, {1, 1, "  kept  "},
			{2, 0, "42"}, {2, 1, "TRUE"}, {2, 2, "cached"},
		}
		for _, check := range checks {
			if got := tableCompareCell(table.Rows[check.row], check.column); got != check.want {
				t.Errorf("cell [%d,%d] = %q, want %q", check.row, check.column, got, check.want)
			}
		}
		for _, row := range table.Rows {
			for _, cell := range row {
				if cell == "SecondOnly" {
					t.Fatal("reader used the second sheet instead of the first")
				}
			}
		}
	})

	t.Run("fallback sheet and XLSX to XLSX comparison", func(t *testing.T) {
		source := filepath.Join(dir, "fallback.xlsx")
		parityTableWriteZip(t, source, map[string]string{
			"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
				`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
				`<sheets><sheet name="Fallback" sheetId="1" r:id="rId9"/></sheets></workbook>`,
			"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
				`<row r="1"><c r="A1" t="inlineStr"><is><t>key</t></is></c><c r="B1" t="inlineStr"><is><t>value</t></is></c></row>` +
				`<row r="2"><c r="A2" t="inlineStr"><is><t>row</t></is></c><c r="B2" t="inlineStr"><is><t>old</t></is></c></row>` +
				`</sheetData></worksheet>`,
		})
		target := filepath.Join(dir, "target.xlsx")
		parityTableWriteZip(t, target, map[string]string{
			"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
				`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
				`<sheets><sheet name="Data" sheetId="1" r:id="rId1"/></sheets></workbook>`,
			"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="/xl/worksheets/custom.xml"/>` +
				`</Relationships>`,
			"xl/worksheets/custom.xml": `<?xml version="1.0" encoding="UTF-8"?>` +
				`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
				`<row r="1"><c r="A1" t="inlineStr"><is><t>key</t></is></c><c r="B1" t="inlineStr"><is><t>value</t></is></c></row>` +
				`<row r="2"><c r="A2" t="inlineStr"><is><t>row</t></is></c><c r="B2" t="inlineStr"><is><t>new</t></is></c></row>` +
				`</sheetData></worksheet>`,
		})
		sourceTable := parityTableLoad(t, source)
		targetTable := parityTableLoad(t, target)
		report, problem := compareTableCompareTables(context.Background(), sourceTable, targetTable,
			tableCompareOptions{FirstRowHeader: true, IgnoreEmptyRows: true})
		if problem.Kind != tableCompareProblemNone {
			t.Fatalf("XLSX comparison problem = %d", problem.Kind)
		}
		if report.Summary.Rows != 1 || report.Summary.Changed != 1 ||
			report.Summary.CellDifferences != 1 || report.Summary.HeaderDifferences != 0 {
			t.Fatalf("XLSX comparison summary = %+v", report.Summary)
		}
	})
}

func TestParityTableCompareXLSXBoundaries(t *testing.T) {
	dir := t.TempDir()

	t.Run("archive validation", func(t *testing.T) {
		invalid := parityTableWriteFile(t, dir, "invalid.xlsx", "not a zip archive")
		_, problem := loadTableCompareTable(context.Background(), invalid)
		parityTableFailure(t, problem, tableCompareXLSXInvalid, "invalid zip")

		slipDir := filepath.Join(dir, "slip")
		if err := os.Mkdir(slipDir, 0o755); err != nil {
			t.Fatal(err)
		}
		slip := filepath.Join(slipDir, "slip.xlsx")
		parityTableWriteZip(t, slip, map[string]string{"../evil.xml": "<worksheet/>"})
		_, problem = loadTableCompareTable(context.Background(), slip)
		parityTableFailure(t, problem, tableCompareXLSXInvalid, "zip path traversal")
		if _, err := os.Stat(filepath.Join(dir, "evil.xml")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("zip path traversal created a file")
		}
		if _, err := os.Stat(filepath.Join(slipDir, "evil.xml")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("zip path traversal touched the archive folder")
		}

		encrypted, problem := newTableCompareXLSXArchive(&zip.Reader{File: []*zip.File{{
			FileHeader: zip.FileHeader{Name: "xl/workbook.xml", Flags: 0x1},
		}}})
		if encrypted != nil {
			t.Fatal("encrypted zip entry was accepted")
		}
		parityTableFailure(t, problem, tableCompareXLSXInvalid, "encrypted zip entry")

		tooMany := make([]*zip.File, tableCompareMaxZipEntries+1)
		for index := range tooMany {
			tooMany[index] = &zip.File{}
		}
		_, problem = newTableCompareXLSXArchive(&zip.Reader{File: tooMany})
		parityTableFailure(t, problem, tableCompareXLSXUnsafe, "too many zip entries")

		half := uint64(tableCompareExpandedLimitBytes / 2)
		_, problem = newTableCompareXLSXArchive(&zip.Reader{File: []*zip.File{
			{FileHeader: zip.FileHeader{Name: "a", UncompressedSize64: half}},
			{FileHeader: zip.FileHeader{Name: "b", UncompressedSize64: half + 1}},
		}})
		parityTableFailure(t, problem, tableCompareXLSXUnsafe, "declared expanded limit")

		oversized := &tableCompareXLSXArchive{
			files: map[string]*zip.File{
				"xl/workbook.xml": {FileHeader: zip.FileHeader{
					Name: "xl/workbook.xml", UncompressedSize64: uint64(tableCompareXMLLimitBytes + 1),
				}},
			},
			remaining: tableCompareXMLLimitBytes + 1,
		}
		_, found, problem := oversized.read("xl/workbook.xml")
		if !found {
			t.Fatal("synthetic oversized entry was not found")
		}
		parityTableFailure(t, problem, tableCompareXLSXUnsafe, "oversized XML entry")

		limited := &tableCompareXLSXArchive{
			files: map[string]*zip.File{
				"xl/workbook.xml": {FileHeader: zip.FileHeader{
					Name: "xl/workbook.xml", UncompressedSize64: 11,
				}},
			},
			remaining: 10,
		}
		_, _, problem = limited.read("xl/workbook.xml")
		parityTableFailure(t, problem, tableCompareXLSXExpandedTooLarge, "remaining expanded budget")

		if _, err := readTableCompareZipEntryLimited(strings.NewReader("0123456789A"), 10); !errors.Is(err, errTableCompareEntryTooLarge) {
			t.Fatalf("limited read error = %v", err)
		}
		if data, err := readTableCompareZipEntryLimited(strings.NewReader("0123456789"), 10); err != nil || string(data) != "0123456789" {
			t.Fatalf("limited read at the boundary = %q, %v", data, err)
		}
	})

	t.Run("workbook relationships and sheet XML validation", func(t *testing.T) {
		if _, _, problem := parseTableCompareWorkbook([]byte("<foo/>")); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("wrong workbook root problem = %d", problem.Kind)
		}
		if _, _, problem := parseTableCompareWorkbook([]byte(
			`<workbook><sheets><sheet name="S" r:id="r1"/></sheets>`)); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("truncated workbook problem = %d", problem.Kind)
		}
		if _, _, problem := parseTableCompareWorkbook([]byte(
			`<workbook><sheets/></workbook>`)); problem.Kind != tableCompareXLSXNoSheet {
			t.Fatalf("workbook without sheets problem = %d", problem.Kind)
		}
		if _, _, problem := parseTableCompareRelationships([]byte(
			`<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml" TargetMode="External"/></Relationships>`),
			"rId1"); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("external relationship problem = %d", problem.Kind)
		}
		if _, _, problem := parseTableCompareRelationships([]byte(
			`<Relationships><Relationship Id="rId1" Target="a.xml"/><Relationship Id="rId1" Target="b.xml"/></Relationships>`),
			"rId1"); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("duplicate relationship problem = %d", problem.Kind)
		}
		if _, problem := resolveTableCompareXLSXTarget("../outside.xml"); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("relationship traversal problem = %d", problem.Kind)
		}
		if _, problem := resolveTableCompareXLSXTarget("worksheets/../sheet1.xml"); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("nested relationship traversal problem = %d", problem.Kind)
		}

		parse := func(xml string, shared []string) ([][]string, int, tableCompareProblem) {
			return parseTableCompareWorksheet(context.Background(), []byte(xml), shared)
		}
		if _, _, problem := parse("<foo/>", nil); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("wrong worksheet root problem = %d", problem.Kind)
		}
		if _, _, problem := parse("<!DOCTYPE worksheet><worksheet/>", nil); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("XML directive problem = %d", problem.Kind)
		}
		deep := "<worksheet><sheetData>" + strings.Repeat("<x>", 70) + strings.Repeat("</x>", 70) + "</sheetData></worksheet>"
		if _, _, problem := parse(deep, nil); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("deep XML problem = %d", problem.Kind)
		}
		tooWide := `<worksheet><sheetData><row r="1"><c r="XFE1"><v>1</v></c></row></sheetData></worksheet>`
		if _, _, problem := parse(tooWide, nil); problem.Kind != tableCompareTooManyColumns {
			t.Fatalf("out-of-range column problem = %d", problem.Kind)
		}
		tooLow := `<worksheet><sheetData><row r="100001"><c r="A100001"><v>1</v></c></row></sheetData></worksheet>`
		if _, _, problem := parse(tooLow, nil); problem.Kind != tableCompareTooManyRows {
			t.Fatalf("out-of-range row problem = %d", problem.Kind)
		}
		mismatch := `<worksheet><sheetData><row r="1"><c r="A2"><v>1</v></c></row></sheetData></worksheet>`
		if _, _, problem := parse(mismatch, nil); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("mismatched cell row problem = %d", problem.Kind)
		}
		duplicate := `<worksheet><sheetData><row r="1"/><row r="1"/></sheetData></worksheet>`
		if _, _, problem := parse(duplicate, nil); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("duplicate row problem = %d", problem.Kind)
		}
		badShared := `<worksheet><sheetData><row r="1"><c r="A1" t="s"><v>1</v></c></row></sheetData></worksheet>`
		if _, _, problem := parse(badShared, []string{"only"}); problem.Kind != tableCompareXLSXInvalid {
			t.Fatalf("shared string index problem = %d", problem.Kind)
		}

		var cells strings.Builder
		for column := 1; column <= 11; column++ {
			reference := tableCompareColumnLetters(column) + "100000"
			cells.WriteString(`<c r="` + reference + `"><v>1</v></c>`)
		}
		tooManyCells := `<worksheet><sheetData><row r="100000">` + cells.String() + `</row></sheetData></worksheet>`
		if _, _, problem := parse(tooManyCells, nil); problem.Kind != tableCompareTooManyCells {
			t.Fatalf("XLSX cell limit problem = %d", problem.Kind)
		}

		rows, columns, problem := parse(
			`<worksheet><sheetData><row r="100000"><c r="A100000"><v>1</v></c></row></sheetData></worksheet>`, nil)
		if problem.Kind != tableCompareProblemNone || len(rows) != tableCompareMaxRows || columns != 1 ||
			tableCompareCell(rows[tableCompareMaxRows-1], 0) != "1" {
			t.Fatalf("row boundary = rows %d columns %d problem %d", len(rows), columns, problem.Kind)
		}
	})
}

func TestParityTableCompareExportSafetyAndFormats(t *testing.T) {
	dir := t.TempDir()
	source := parityTableWriteFile(t, dir, "source.csv",
		"key,value\nkeep,\" keep & < > \"\"q\"\" \"\nfill,\nconflict,left\nsource-only,s\nblank-both,\n")
	target := parityTableWriteFile(t, dir, "target.csv",
		"key,value\nkeep,\" keep & < > \"\"q\"\" \"\nfill,from-target\nconflict,right\ntarget-only,t\n")
	sourceBefore, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	targetBefore, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	targetInfo, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	sourceTable := parityTableLoad(t, source)
	targetTable := parityTableLoad(t, target)
	report, problem := compareTableCompareTables(context.Background(), sourceTable, targetTable,
		tableCompareOptions{FirstRowHeader: true, KeyColumns: "key", IgnoreEmptyRows: true})
	if problem.Kind != tableCompareProblemNone {
		t.Fatalf("compare problem = %d", problem.Kind)
	}
	defaultRows := [][]string{
		{"key", "value"},
		{"keep", ` keep & < > "q" `},
		{"fill", "from-target"},
		{"conflict", "left"},
		{"source-only", "s"},
		{"blank-both", ""},
		{"target-only", "t"},
	}
	targetRows := [][]string{
		{"key", "value"},
		{"keep", ` keep & < > "q" `},
		{"fill", "from-target"},
		{"conflict", "right"},
		{"source-only", "s"},
		{"blank-both", ""},
		{"target-only", "t"},
	}
	if got := tableCompareMergedRows(report, false); !reflect.DeepEqual(got, defaultRows) {
		t.Fatalf("default merged rows = %#v", got)
	}
	if got := tableCompareMergedRows(report, true); !reflect.DeepEqual(got, targetRows) {
		t.Fatalf("target-preferred merged rows = %#v", got)
	}
	if got := tableCompareDefaultExportPath(report); got != filepath.Join(dir, "source-merged.csv") {
		t.Fatalf("default export path = %q", got)
	}

	headerSource := &tableCompareTable{
		Rows: [][]string{{"name", "value"}, {"a", "1"}}, MaxColumns: 2,
	}
	headerTarget := &tableCompareTable{
		Rows: [][]string{{"Name", "other"}, {"a", "1"}}, MaxColumns: 2,
	}
	headerReport, problem := compareTableCompareTables(context.Background(), headerSource, headerTarget,
		tableCompareOptions{FirstRowHeader: true, IgnoreEmptyRows: true})
	if problem.Kind != tableCompareProblemNone {
		t.Fatal("header preference compare failed")
	}
	if got := tableCompareMergedRows(headerReport, false)[0]; !reflect.DeepEqual(got, []string{"name", "value"}) {
		t.Fatalf("default merged header = %#v", got)
	}
	if got := tableCompareMergedRows(headerReport, true)[0]; !reflect.DeepEqual(got, []string{"Name", "other"}) {
		t.Fatalf("target-preferred merged header = %#v", got)
	}

	ctx := context.Background()
	csvDest := filepath.Join(dir, "merged.csv")
	problem = exportTableCompareMerged(ctx, csvDest, report, false)
	parityTableFailure(t, problem, tableCompareProblemNone, "CSV export")
	if got := parityTableLoad(t, csvDest).Rows; !reflect.DeepEqual(got, defaultRows) {
		t.Fatalf("CSV export rows = %#v", got)
	}
	tsvDest := filepath.Join(dir, "merged.tsv")
	problem = exportTableCompareMerged(ctx, tsvDest, report, true)
	parityTableFailure(t, problem, tableCompareProblemNone, "TSV export")
	if got := parityTableLoad(t, tsvDest).Rows; !reflect.DeepEqual(got, targetRows) {
		t.Fatalf("TSV export rows = %#v", got)
	}
	xlsxDest := filepath.Join(dir, "merged.xlsx")
	problem = exportTableCompareMerged(ctx, xlsxDest, report, true)
	parityTableFailure(t, problem, tableCompareProblemNone, "XLSX export")
	if got := parityTableLoad(t, xlsxDest).Rows; !reflect.DeepEqual(got, targetRows) {
		t.Fatalf("XLSX export rows = %#v", got)
	}

	existing := parityTableWriteFile(t, dir, "existing.csv", "ORIGINAL")
	problem = exportTableCompareMerged(ctx, existing, report, false)
	parityTableFailure(t, problem, tableCompareExportExists, "existing destination")
	if got, err := os.ReadFile(existing); err != nil || string(got) != "ORIGINAL" {
		t.Fatalf("existing destination changed: %q, %v", got, err)
	}
	problem = exportTableCompareMerged(ctx, source, report, false)
	parityTableFailure(t, problem, tableCompareExportOriginal, "source overwrite")
	problem = exportTableCompareMerged(ctx, target, report, true)
	parityTableFailure(t, problem, tableCompareExportOriginal, "target overwrite")
	badExtension := filepath.Join(dir, "merged.json")
	problem = exportTableCompareMerged(ctx, badExtension, report, false)
	parityTableFailure(t, problem, tableCompareExportExtension, "bad extension")
	if _, err := os.Stat(badExtension); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unsupported export extension created a file")
	}
	missingParent := filepath.Join(dir, "missing", "merged.csv")
	problem = exportTableCompareMerged(ctx, missingParent, report, false)
	parityTableFailure(t, problem, tableCompareExportCreateFailed, "missing destination folder")

	alias := filepath.Join(dir, "alias.csv")
	if err := os.Symlink(source, alias); err == nil {
		problem = exportTableCompareMerged(ctx, alias, report, false)
		parityTableFailure(t, problem, tableCompareExportOriginal, "symlink to source")
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	canceledDest := filepath.Join(dir, "canceled.csv")
	problem = exportTableCompareMerged(canceled, canceledDest, report, false)
	parityTableFailure(t, problem, tableCompareProblemNone, "canceled export")
	if _, err := os.Stat(canceledDest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("canceled export created a file")
	}

	badReport := &tableCompareReport{
		SourcePath: source, TargetPath: target, MaxColumns: 1,
		Rows: []tableCompareRow{{
			Index: 0, Status: tableCompareChanged,
			Source: []string{"\x01"}, Changed: []bool{true},
		}},
	}
	badDest := filepath.Join(dir, "write-failure.xlsx")
	problem = exportTableCompareMerged(ctx, badDest, badReport, false)
	parityTableFailure(t, problem, tableCompareExportWriteFailed, "write failure")
	if _, err := os.Stat(badDest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed export left a partial merged copy behind")
	}

	afterSource, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	afterTarget, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	afterSourceInfo, _ := os.Stat(source)
	afterTargetInfo, _ := os.Stat(target)
	if !bytes.Equal(sourceBefore, afterSource) || !bytes.Equal(targetBefore, afterTarget) {
		t.Fatal("export changed an original file")
	}
	if sourceInfo.Mode() != afterSourceInfo.Mode() || targetInfo.Mode() != afterTargetInfo.Mode() {
		t.Fatal("export changed an original file mode")
	}
}

func TestParityTableCompareAsyncCancellationDropsStaleResult(t *testing.T) {
	dir := t.TempDir()
	sourceA := parityTableWriteFile(t, dir, "source-a.csv", "key,val\nrow,oldA\n")
	targetB := parityTableWriteFile(t, dir, "target-b.csv", "key,val\nrow,newB\n")
	sourceC := parityTableWriteFile(t, dir, "source-c.csv", "key,val\nrow,newC\n")
	sourceBytes, err := os.ReadFile(sourceA)
	if err != nil {
		t.Fatal(err)
	}
	targetBytes, err := os.ReadFile(targetB)
	if err != nil {
		t.Fatal(err)
	}

	oldLoad := tableCompareLoad
	t.Cleanup(func() { tableCompareLoad = oldLoad })
	var calls atomic.Int32
	firstStarted := make(chan struct{})
	firstCanceled := make(chan struct{})
	firstReturned := make(chan struct{})
	releaseFirst := make(chan struct{})
	tableCompareLoad = func(ctx context.Context, path string) (*tableCompareTable, tableCompareProblem) {
		if calls.Add(1) == 1 {
			defer close(firstReturned)
			close(firstStarted)
			<-ctx.Done()
			close(firstCanceled)
			<-releaseFirst
			return nil, tableCompareProblemAt(tableCompareFileUnreadable)
		}
		return loadTableCompareTable(ctx, path)
	}

	a := newApp(fakeOpener{})
	tt := parityTablePageTester(t, a)
	if err := tt.Click("Source file path"); err != nil {
		t.Fatalf("focus source path: %v", err)
	}
	tt.Type(sourceA)
	if err := tt.Click("Target file path"); err != nil {
		t.Fatalf("focus target path: %v", err)
	}
	tt.Type(targetB)
	redraw()
	tt.Frame()
	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("start first comparison: %v", err)
	}
	parityTableReceive(t, firstStarted, "first comparison to start")
	parityTableWait(t, tt, "loading state", func() bool {
		button, ok := tt.AccessByRole(ui.RoleButton, "Compare tables")
		return ok && button.Disabled && tt.HasText("Comparing tables…")
	})

	if err := tt.Click("Source file path"); err != nil {
		t.Fatalf("focus source path during comparison: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Type(sourceC)
	parityTableReceive(t, firstCanceled, "first comparison cancellation")
	parityTableWait(t, tt, "loading state cleared", func() bool {
		button, ok := tt.AccessByRole(ui.RoleButton, "Compare tables")
		return ok && !button.Disabled && !tt.HasText("Comparing tables…")
	})

	if err := tt.Click("Compare tables"); err != nil {
		t.Fatalf("start second comparison: %v", err)
	}
	parityTableWait(t, tt, "second comparison result", func() bool {
		return tt.HasText("Comparison result") && tt.HasText("newC") && tt.HasText("newB")
	})

	close(releaseFirst)
	parityTableReceive(t, firstReturned, "stale comparison to return")
	for range 10 {
		time.Sleep(time.Millisecond)
		redraw()
		tt.Frame()
	}
	if tt.HasText("Could not read the file.") || tt.HasText("oldA") {
		t.Fatal("a canceled comparison's stale result reached the page")
	}
	if !tt.HasText("Comparison result") || !tt.HasText("newC") || !tt.HasText("newB") {
		t.Fatal("a stale result overwrote the current comparison")
	}
	if got, err := os.ReadFile(sourceA); err != nil || !bytes.Equal(got, sourceBytes) {
		t.Fatal("comparison changed the source file")
	}
	if got, err := os.ReadFile(targetB); err != nil || !bytes.Equal(got, targetBytes) {
		t.Fatal("comparison changed the target file")
	}
}

func TestParityTableCompareTranslationsCoverEveryLanguage(t *testing.T) {
	keys := []string{
		"Compare CSV, TSV, and XLSX tables in a separate tab.",
		"Table compare",
		"Table compare is unavailable in this window.",
		"Choose target table",
		"Choose source table",
		"Choose file",
		"Table files",
		"Save merged copy",
		"Save",
		"Back",
		"Return to the previous tab",
		"Compare CSV, TSV, and XLSX tables without changing the original files.",
		"Export copy…",
		"Export copy",
		"Save a separate merged copy without changing either original file.",
		"Source and target files",
		"The original files are only read. Export creates a separate merged copy.",
		"Compare",
		"Compare tables",
		"Read both files and compare their rows and cells.",
		"Target file",
		"Target file path",
		"Path to a local CSV, TSV, or XLSX file",
		"Choose target file",
		"Choose the target table.",
		"Source file",
		"Source file path",
		"Choose source file",
		"Choose the source table.",
		"Difference settings",
		"Options that control matching and which differences are shown.",
		"First row contains column names",
		"Treat the first row as column headers instead of data.",
		"Ignore empty rows",
		"Skip rows whose cells are all blank.",
		"%d aligned rows · %d changed · %d only in source · %d only in target",
		"%d cell differences · %d column header differences",
		"%d more column header differences not shown",
		"A cell is larger than the 1 MB limit.",
		"Choose a .csv, .tsv, or .xlsx filename for the merged copy.",
		"Choose a file instead of a folder.",
		"Choose a regular local file.",
		"Choose a source file and a target file.",
		"Choose a source file path.",
		"Choose a target file path.",
		"Column",
		"Column %s: source %q, target %q",
		"Column header differences",
		"Column numbers or header names, separated by commas",
		"Comparing tables…",
		"Comparison result",
		"Could not choose a save location for the merged copy.",
		"Could not choose the source file.",
		"Could not choose the target file.",
		"Could not create the merged copy.",
		"Could not find the file.",
		"Could not parse the CSV or TSV file at line %d, column %d.",
		"Could not read the XLSX workbook. The file is damaged or unsupported.",
		"Could not read the file.",
		"Could not write the merged copy.",
		"Difference",
		"Different",
		"Enter column numbers or header names separated by commas.",
		"Ignore capitalization when matching rows and cells.",
		"Ignore case",
		"Ignore spaces and tabs at the edges of a cell when comparing.",
		"Input limits: local CSV, TSV, or XLSX files up to 16 MB. Each table may have at most 100,000 rows, 2,000 columns, and 1,000,000 cells; XLSX workbooks may expand to 64 MB.",
		"Keep equal rows in the comparison table.",
		"Key column %d is out of range for the source table.",
		"Key column %d is out of range for the target table.",
		"Key column %s was not found in the source table.",
		"Key column %s was not found in the target table.",
		"Key columns (optional)",
		"Leave empty to align rows by order. Use column numbers or header names when the first row contains column names.",
		"Merged copy exported",
		"Merged copy keeps source values, fills empty cells from target, and uses target for remaining conflicts when enabled.",
		"No rows to display.",
		"Only in source",
		"Only in target",
		"Prefer target values",
		"Reading the source and target files and comparing their rows and cells.",
		"Return is unavailable in this window.",
		"Same",
		"Show unchanged rows",
		"Source column",
		"Source row",
		"Source: %d rows, %d columns · Target: %d rows, %d columns",
		"Target column",
		"Target row",
		"The XLSX workbook exceeds safe decompression limits.",
		"The XLSX workbook expands beyond the 64 MB limit.",
		"The XLSX workbook has no worksheet.",
		"The destination already exists. Choose a new filename for the merged copy.",
		"The file is larger than the 16 MB limit.",
		"The file is not valid UTF-8 text.",
		"The merged copy cannot replace the source or target file.",
		"The source and target files were not changed.",
		"The table contains an unsupported text character.",
		"The table has more than 1,000,000 cells.",
		"The table has more than 100,000 rows.",
		"The table has more than 2,000 columns.",
		"The tables match.",
		"Trim surrounding whitespace",
		"Unsupported file type. Choose a CSV, TSV, or XLSX file.",
		"Use target values for conflicting cells in the exported merged copy.",
	}
	for _, language := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		catalog, ok := i18n.Translations[language]
		if !ok {
			t.Fatalf("missing translation catalog %q", language)
		}
		for _, key := range keys {
			translated, ok := catalog[key]
			if !ok || translated == "" || translated == key {
				t.Errorf("%s is missing a translated entry for %q", language, key)
				continue
			}
			for _, directive := range []string{"%d", "%s", "%q"} {
				if strings.Count(translated, directive) != strings.Count(key, directive) {
					t.Errorf("%s translation for %q changes %s placeholders", language, key, directive)
				}
			}
		}
	}
}
