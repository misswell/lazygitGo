package app

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chooseTableCompareFile = func(options mygo.OpenDialogOptions) ([]string, error) {
	return mygo.Dialog.Open(options)
}

var chooseTableCompareSavePath = func(options mygo.SaveDialogOptions) (string, error) {
	return mygo.Dialog.Save(options)
}

var tableCompareLoad = loadTableCompareTable

type tableCompareInputSignature struct {
	SourcePath string
	TargetPath string
	Options    tableCompareOptions
}

type tableCompareViewSnapshot struct {
	Report        *tableCompareReport
	ShowUnchanged bool
}

type tableComparePageState struct {
	app    *app
	window *ui.Context

	sourcePath      *ui.Signal[string]
	targetPath      *ui.Signal[string]
	firstRowHeader  *ui.Signal[bool]
	keyColumns      *ui.Signal[string]
	ignoreCase      *ui.Signal[bool]
	trimSpace       *ui.Signal[bool]
	ignoreEmptyRows *ui.Signal[bool]
	showUnchanged   *ui.Signal[bool]
	preferTarget    *ui.Signal[bool]

	loading       *ui.Signal[bool]
	report        *ui.Signal[*tableCompareReport]
	problem       *ui.Signal[tableCompareProblem]
	exporting     *ui.Signal[bool]
	exportProblem *ui.Signal[tableCompareProblem]
	exported      *ui.Signal[string]

	inputSignature  *ui.Memo[tableCompareInputSignature]
	viewState       *ui.Memo[tableCompareViewSnapshot]
	compareSequence atomic.Uint64
	exportSequence  atomic.Uint64
	sourcePickSeq   atomic.Uint64
	targetPickSeq   atomic.Uint64
	compareCancel   context.CancelFunc
	exportCancel    context.CancelFunc
}

func newTableComparePageState(a *app) *tableComparePageState {
	state := &tableComparePageState{
		app:             a,
		window:          ui.Current(),
		sourcePath:      ui.NewSignal(""),
		targetPath:      ui.NewSignal(""),
		firstRowHeader:  ui.NewSignal(true),
		keyColumns:      ui.NewSignal(""),
		ignoreCase:      ui.NewSignal(false),
		trimSpace:       ui.NewSignal(false),
		ignoreEmptyRows: ui.NewSignal(true),
		showUnchanged:   ui.NewSignal(true),
		preferTarget:    ui.NewSignal(false),
		loading:         ui.NewSignal(false),
		report:          ui.NewSignalFunc[*tableCompareReport](nil, func(left, right *tableCompareReport) bool { return left == right }),
		problem:         ui.NewSignal(tableCompareProblem{}),
		exporting:       ui.NewSignal(false),
		exportProblem:   ui.NewSignal(tableCompareProblem{}),
		exported:        ui.NewSignal(""),
	}
	state.inputSignature = ui.NewMemo(func() tableCompareInputSignature {
		return tableCompareInputSignature{
			SourcePath: state.sourcePath.Get(),
			TargetPath: state.targetPath.Get(),
			Options: tableCompareOptions{
				FirstRowHeader:  state.firstRowHeader.Get(),
				KeyColumns:      state.keyColumns.Get(),
				IgnoreCase:      state.ignoreCase.Get(),
				TrimSpace:       state.trimSpace.Get(),
				IgnoreEmptyRows: state.ignoreEmptyRows.Get(),
			},
		}
	})
	state.viewState = ui.NewMemo(func() tableCompareViewSnapshot {
		return tableCompareViewSnapshot{
			Report:        state.report.Get(),
			ShowUnchanged: state.showUnchanged.Get(),
		}
	})
	return state
}

func (s *tableComparePageState) options() tableCompareOptions {
	return tableCompareOptions{
		FirstRowHeader:  s.firstRowHeader.Peek(),
		KeyColumns:      s.keyColumns.Peek(),
		IgnoreCase:      s.ignoreCase.Peek(),
		TrimSpace:       s.trimSpace.Peek(),
		IgnoreEmptyRows: s.ignoreEmptyRows.Peek(),
	}
}

func (s *tableComparePageState) cancelCompare() {
	s.compareSequence.Add(1)
	if s.compareCancel != nil {
		s.compareCancel()
		s.compareCancel = nil
	}
}

func (s *tableComparePageState) cancelExport() {
	s.exportSequence.Add(1)
	if s.exportCancel != nil {
		s.exportCancel()
		s.exportCancel = nil
	}
}

func (s *tableComparePageState) clearResult() {
	s.cancelCompare()
	s.cancelExport()
	s.loading.Set(false)
	s.report.Set(nil)
	s.problem.Set(tableCompareProblem{})
	s.exporting.Set(false)
	s.exportProblem.Set(tableCompareProblem{})
	s.exported.Set("")
}

func (s *tableComparePageState) close() {
	s.compareSequence.Add(1)
	s.exportSequence.Add(1)
	s.sourcePickSeq.Add(1)
	s.targetPickSeq.Add(1)
	if s.compareCancel != nil {
		s.compareCancel()
		s.compareCancel = nil
	}
	if s.exportCancel != nil {
		s.exportCancel()
		s.exportCancel = nil
	}
}

func (s *tableComparePageState) leave() {
	if s.app.closeTab != nil {
		s.app.closeTab()
		return
	}
	if s.app.openHomeTab != nil {
		s.app.openHomeTab()
		return
	}
	s.problem.Set(tableCompareProblemAt(tableCompareReturnUnavailable))
}

func (s *tableComparePageState) choose(source bool) {
	sequence := &s.targetPickSeq
	title := tr("Choose target table")
	failed := tableCompareChooseTargetFailed
	if source {
		sequence = &s.sourcePickSeq
		title = tr("Choose source table")
		failed = tableCompareChooseSourceFailed
	}
	sequence.Add(1)
	token := sequence.Load()
	defaultPath := strings.TrimSpace(s.targetPath.Peek())
	if source {
		defaultPath = strings.TrimSpace(s.sourcePath.Peek())
	}
	options := mygo.OpenDialogOptions{
		Parent:      s.app.window,
		Title:       title,
		DefaultPath: defaultPath,
		ButtonLabel: tr("Choose file"),
		Filters: []mygo.FileFilter{
			{Name: tr("Table files"), Extensions: []string{"csv", "tsv", "xlsx"}},
		},
	}
	go func() {
		defer s.app.recoverBackground()
		paths, err := chooseTableCompareFile(options)
		s.window.Post(safeEvent0(func() {
			if sequence.Load() != token {
				return
			}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				s.problem.Set(tableCompareProblemAt(failed))
				return
			}
			if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
				return
			}
			if source {
				s.sourcePath.Set(paths[0])
			} else {
				s.targetPath.Set(paths[0])
			}
			s.clearResult()
			redraw()
		}))
	}()
}

func (s *tableComparePageState) compare() {
	if s.loading.Peek() {
		return
	}
	source := strings.TrimSpace(s.sourcePath.Peek())
	target := strings.TrimSpace(s.targetPath.Peek())
	switch {
	case source == "" && target == "":
		s.clearResult()
		s.problem.Set(tableCompareProblemAt(tableCompareMissingBoth))
		return
	case source == "":
		s.clearResult()
		s.problem.Set(tableCompareProblemAt(tableCompareMissingSource))
		return
	case target == "":
		s.clearResult()
		s.problem.Set(tableCompareProblemAt(tableCompareMissingTarget))
		return
	}
	source = expandHome(source)
	target = expandHome(target)
	if tableCompareFormatForPath(source) == tableCompareFormatNone ||
		tableCompareFormatForPath(target) == tableCompareFormatNone {
		s.clearResult()
		s.problem.Set(tableCompareProblemAt(tableCompareUnsupportedType))
		return
	}

	s.clearResult()
	s.compareSequence.Add(1)
	sequence := s.compareSequence.Load()
	ctx, cancel := context.WithCancel(context.Background())
	s.compareCancel = cancel
	s.loading.Set(true)
	options := s.options()
	go func() {
		defer s.app.recoverBackground()
		sourceTable, problem := tableCompareLoad(ctx, source)
		if problem.Kind != tableCompareProblemNone {
			s.finishCompare(ctx, sequence, nil, problem)
			return
		}
		if ctx.Err() != nil {
			return
		}
		targetTable, problem := tableCompareLoad(ctx, target)
		if problem.Kind != tableCompareProblemNone {
			s.finishCompare(ctx, sequence, nil, problem)
			return
		}
		report, problem := compareTableCompareTables(ctx, sourceTable, targetTable, options)
		s.finishCompare(ctx, sequence, report, problem)
	}()
}

func (s *tableComparePageState) finishCompare(ctx context.Context, sequence uint64, report *tableCompareReport, problem tableCompareProblem) {
	s.window.Post(safeEvent0(func() {
		if s.compareSequence.Load() != sequence {
			return
		}
		s.compareCancel = nil
		s.loading.Set(false)
		if ctx.Err() != nil {
			return
		}
		if problem.Kind != tableCompareProblemNone {
			s.report.Set(nil)
			s.problem.Set(problem)
		} else {
			s.problem.Set(tableCompareProblem{})
			s.report.Set(report)
		}
		redraw()
	}))
}

func (s *tableComparePageState) exportMerged() {
	report := s.report.Peek()
	if report == nil || s.loading.Peek() || s.exporting.Peek() {
		return
	}
	s.cancelExport()
	s.exportSequence.Add(1)
	sequence := s.exportSequence.Load()
	ctx, cancel := context.WithCancel(context.Background())
	s.exportCancel = cancel
	s.exporting.Set(true)
	s.exportProblem.Set(tableCompareProblem{})
	s.exported.Set("")
	preferTarget := s.preferTarget.Peek()
	options := mygo.SaveDialogOptions{
		Parent:      s.app.window,
		Title:       tr("Save merged copy"),
		DefaultPath: tableCompareDefaultExportPath(report),
		ButtonLabel: tr("Save"),
		Filters: []mygo.FileFilter{
			{Name: tr("Table files"), Extensions: []string{"csv", "tsv", "xlsx"}},
		},
	}
	go func() {
		defer s.app.recoverBackground()
		destination, dialogErr := chooseTableCompareSavePath(options)
		problem := tableCompareProblem{}
		if dialogErr == nil && strings.TrimSpace(destination) != "" {
			problem = exportTableCompareMerged(ctx, destination, report, preferTarget)
		}
		s.window.Post(safeEvent0(func() {
			if s.exportSequence.Load() != sequence {
				return
			}
			s.exportCancel = nil
			s.exporting.Set(false)
			if ctx.Err() != nil {
				return
			}
			if dialogErr != nil {
				if errors.Is(dialogErr, context.Canceled) {
					return
				}
				s.exportProblem.Set(tableCompareProblemAt(tableCompareExportChooseFailed))
				redraw()
				return
			}
			destination = strings.TrimSpace(destination)
			if destination == "" {
				redraw()
				return
			}
			if problem.Kind != tableCompareProblemNone {
				s.exportProblem.Set(problem)
			} else {
				s.exported.Set(filepath.Clean(expandHome(destination)))
			}
			redraw()
		}))
	}()
}

func tableCompareDefaultExportPath(report *tableCompareReport) string {
	source := expandHome(strings.TrimSpace(report.SourcePath))
	extension := report.SourceFormat.extension()
	if extension == "" {
		extension = ".csv"
	}
	name := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	if name == "" {
		name = "table"
	}
	return filepath.Join(filepath.Dir(source), name+"-merged"+extension)
}

func (a *app) professionalTableComparePage() {
	a.attachUI()
	state := newTableComparePageState(a)
	ready := false
	ui.Watch(state.inputSignature.Get, func(now, previous tableCompareInputSignature) {
		if !ready {
			ready = true
			return
		}
		if now != previous {
			state.clearResult()
			redraw()
		}
	})
	ui.OnCleanup(safeEvent0(state.close))

	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0), style.Gap(0),
		style.Background(style.Palette.Background)).Children(func() {
		a.tableCompareHeader(state)
		ui.Divider()
		ui.ScrollView().Label(tr("Table compare")).Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1280), style.Gap(14), style.Padding(16, 18)).Children(func() {
				state.optionsView()
				state.fileView()
				state.statusView()
				ui.DynamicOn(state.viewState.Get, func(snapshot tableCompareViewSnapshot) {
					if snapshot.Report == nil {
						return
					}
					state.resultView(snapshot.Report, snapshot.ShowUnchanged)
				})
			})
		})
	})
}

func (a *app) tableCompareHeader(state *tableComparePageState) {
	ui.Row().Role(ui.RoleToolbar).Style(style.Width(style.Fill), style.Height(56), style.NoShrink(true),
		style.Align(style.Center), style.Gap(10), style.Padding(0, 14)).Children(func() {
		back := navButton(tr("Back")).Label(tr("Back")).Tooltip(tr("Return to the previous tab"))
		back.OnClick(handler(state.leave))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(1)).Children(func() {
			ui.Text(tr("Table compare")).Style(style.FontSize(17), style.FontWeight(style.Bold), style.SingleLine(true))
			ui.Text(tr("Compare CSV, TSV, and XLSX tables without changing the original files.")).
				Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})
		export := navPrimaryButton(tr("Export copy…")).Label(tr("Export copy")).
			Tooltip(tr("Save a separate merged copy without changing either original file.")).
			Disabled(liveBool(func() bool {
				return state.report.Get() == nil || state.loading.Get() || state.exporting.Get()
			}))
		export.OnClick(handler(state.exportMerged))
	})
}

func tableCompareCard() ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Gap(10), style.Padding(14), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(0.75)),
		themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) }))
}

func (s *tableComparePageState) fileView() {
	tableCompareCard().Children(func() {
		ui.Text(tr("Source and target files")).Style(style.FontSize(14), style.FontWeight(style.Bold))
		ui.DynamicOn(func() bool { return s.window.Size().Get().Width < 720 }, func(narrow bool) {
			fields := func() { s.fileField(true, narrow); s.fileField(false, narrow) }
			if narrow {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(fields)
			} else {
				ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Start)).Children(fields)
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Center), style.Wrap(true)).Children(func() {
			ui.Text(tr("The original files are only read. Export creates a separate merged copy.")).
				Style(style.Grow(1), style.MinWidth(220), smallText(1), style.TextColor(style.Palette.TextMuted))
			compare := navPrimaryButton(tr("Compare")).Label(tr("Compare tables")).
				Tooltip(tr("Read both files and compare their rows and cells.")).
				Disabled(liveBool(func() bool { return s.loading.Get() }))
			compare.OnClick(handler(s.compare))
		})
	})
}

func (s *tableComparePageState) fileField(source, narrow bool) {
	label := tr("Target file")
	fieldLabel := tr("Target file path")
	placeholder := tr("Path to a local CSV, TSV, or XLSX file")
	chooseLabel := tr("Choose target file")
	chooseTip := tr("Choose the target table.")
	signal := s.targetPath
	if source {
		label = tr("Source file")
		fieldLabel = tr("Source file path")
		chooseLabel = tr("Choose source file")
		chooseTip = tr("Choose the source table.")
		signal = s.sourcePath
	}
	field := ui.Field(label, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6)).Children(func() {
			input := textInput(signal)
			input.Label(fieldLabel).Placeholder(placeholder)
			input.OnSubmit(handler(s.compare))
			recordedField(input.Element).Label(fieldLabel).Style(style.Grow(1), style.MinWidth(0))
			choose := navButton(tr("Choose file")).Label(chooseLabel).Tooltip(chooseTip).Style(style.NoShrink(true))
			choose.OnClick(handler(func() { s.choose(source) }))
		})
	}).Style(style.Grow(1), style.MinWidth(0))
	if narrow {
		field.Style(style.Width(style.Fill))
	} else {
		field.Style(style.Basis(0))
	}
}

func tableCompareCheckbox(signal *ui.Signal[bool], label, tooltip string) ui.Element {
	box := recordedInput(ui.Checkbox(signal, tr(label)))
	return box.Label(tr(label)).Tooltip(tr(tooltip)).Style(style.NoShrink(true))
}

func (s *tableComparePageState) optionsView() {
	tableCompareCard().Children(func() {
		ui.Text(tr("Difference settings")).Style(style.FontSize(14), style.FontWeight(style.Bold)).
			Tooltip(tr("Options that control matching and which differences are shown."))
		ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Wrap(true), style.Align(style.Center)).Children(func() {
			tableCompareCheckbox(s.firstRowHeader, "First row contains column names",
				"Treat the first row as column headers instead of data.")
			tableCompareCheckbox(s.ignoreEmptyRows, "Ignore empty rows",
				"Skip rows whose cells are all blank.")
			tableCompareCheckbox(s.trimSpace, "Trim surrounding whitespace",
				"Ignore spaces and tabs at the edges of a cell when comparing.")
			tableCompareCheckbox(s.ignoreCase, "Ignore case",
				"Ignore capitalization when matching rows and cells.")
			tableCompareCheckbox(s.showUnchanged, "Show unchanged rows",
				"Keep equal rows in the comparison table.")
			tableCompareCheckbox(s.preferTarget, "Prefer target values",
				"Use target values for conflicting cells in the exported merged copy.")
		})
		ui.Field(tr("Key columns (optional)"), func() {
			input := textInput(s.keyColumns)
			input.Label(tr("Key columns (optional)")).
				Placeholder(tr("Column numbers or header names, separated by commas"))
			input.OnSubmit(handler(s.compare))
			recordedField(input.Element).Label(tr("Key columns (optional)")).
				Style(style.Width(style.Fill), style.MinWidth(0))
		}).Style(style.Width(style.Fill), style.MaxWidth(460)).
			Description(tr("Leave empty to align rows by order. Use column numbers or header names when the first row contains column names."))
		ui.Text(tr("Merged copy keeps source values, fills empty cells from target, and uses target for remaining conflicts when enabled.")).
			Style(smallText(1), style.TextColor(style.Palette.TextMuted))
		ui.Text(tr("Input limits: local CSV, TSV, or XLSX files up to 16 MB. Each table may have at most 100,000 rows, 2,000 columns, and 1,000,000 cells; XLSX workbooks may expand to 64 MB.")).
			Style(smallText(1), style.TextColor(style.Palette.TextMuted))
	})
}

func (s *tableComparePageState) statusView() {
	ui.Show(liveBool(func() bool { return s.loading.Get() }), func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(8, 12),
			style.Background(style.Palette.Accent.Alpha(0.08)),
			themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) })).Children(func() {
			ui.Spinner().Label(tr("Comparing tables…"))
			ui.Text(tr("Reading the source and target files and comparing their rows and cells.")).
				Style(smallText(1), style.TextColor(style.Palette.TextMuted))
		})
	})
	ui.Show(liveBool(func() bool { return s.problem.Get().Kind != tableCompareProblemNone }), func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(10, 12), style.Background(style.Palette.Danger.Alpha(0.1)),
			style.BorderWidth(1), style.BorderColor(style.Palette.Danger.Alpha(0.4)),
			themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) })).Children(func() {
			ui.Text(live(func() string { return tableCompareProblemText(s.problem.Get()) })).
				Selectable().Style(style.TextColor(style.Palette.Danger))
		})
	})
	ui.Show(liveBool(func() bool { return s.exportProblem.Get().Kind != tableCompareProblemNone }), func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(10, 12), style.Background(style.Palette.Danger.Alpha(0.1)),
			style.BorderWidth(1), style.BorderColor(style.Palette.Danger.Alpha(0.4)),
			themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) })).Children(func() {
			ui.Text(live(func() string { return tableCompareProblemText(s.exportProblem.Get()) })).
				Selectable().Style(style.TextColor(style.Palette.Danger))
		})
	})
	ui.Show(liveBool(func() bool { return s.exported.Get() != "" }), func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(4), style.Padding(10, 12), style.Background(style.Palette.Success.Alpha(0.1)),
			style.BorderWidth(1), style.BorderColor(style.Palette.Success.Alpha(0.4)),
			themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) })).Children(func() {
			ui.Text(tr("Merged copy exported")).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Success))
			ui.Text(live(s.exported.Get)).Selectable()
			ui.Text(tr("The source and target files were not changed.")).
				Style(smallText(1), style.TextColor(style.Palette.TextMuted))
		})
	})
}

func (s *tableComparePageState) resultView(report *tableCompareReport, showUnchanged bool) {
	tableCompareCard().Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
			ui.Text(tr("Comparison result")).Style(style.FontSize(14), style.FontWeight(style.Bold), style.Grow(1))
			if report.Summary.Changed == 0 && report.Summary.OnlySource == 0 &&
				report.Summary.OnlyTarget == 0 && report.Summary.HeaderDifferences == 0 {
				ui.Text(tr("The tables match.")).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Success))
			}
		})
		ui.Text(trf("%d aligned rows · %d changed · %d only in source · %d only in target",
			report.Summary.Rows, report.Summary.Changed, report.Summary.OnlySource, report.Summary.OnlyTarget)).
			Style(style.FontWeight(style.Bold))
		ui.Text(trf("%d cell differences · %d column header differences",
			report.Summary.CellDifferences, report.Summary.HeaderDifferences)).
			Style(smallText(1), style.TextColor(style.Palette.TextMuted))
		ui.Text(trf("Source: %d rows, %d columns · Target: %d rows, %d columns",
			report.SourceRowCount, report.SourceColCount, report.TargetRowCount, report.TargetColCount)).
			Style(smallText(1), style.TextColor(style.Palette.TextMuted))
		if report.Summary.HeaderDifferences > 0 {
			ui.Column().Style(style.Width(style.Fill), style.Gap(3), style.Padding(8, 10),
				style.Background(style.Palette.Warning.Alpha(0.1)),
				themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) })).Children(func() {
				ui.Text(tr("Column header differences")).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Warning))
				shown, more := 0, 0
				for _, column := range report.Columns {
					if !column.HeaderDiffers {
						continue
					}
					if shown >= 8 {
						more++
						continue
					}
					ui.Text(trf("Column %s: source %q, target %q",
						tableCompareColumnLetters(column.Index+1), column.SourceHeader, column.TargetHeader))
					shown++
				}
				if more > 0 {
					ui.Text(trf("%d more column header differences not shown", more)).
						Style(style.TextColor(style.Palette.TextMuted))
				}
			})
		}
		rows := tableCompareVisibleRows(report, showUnchanged)
		if len(rows) == 0 {
			ui.Text(tr("No rows to display.")).Style(style.TextColor(style.Palette.TextMuted))
			return
		}
		columns := tableCompareTableColumns(report)
		ui.Table(rows, func(row tableCompareRow) int { return row.Index }, columns, func(row tableCompareRow, column int) {
			tableCompareCellView(report, row, column)
		}).Style(style.Width(style.Fill), style.Height(420), style.NoShrink(true))
	})
}

func tableCompareVisibleRows(report *tableCompareReport, showUnchanged bool) []tableCompareRow {
	if showUnchanged {
		return report.Rows
	}
	rows := make([]tableCompareRow, 0, report.Summary.Changed+report.Summary.OnlySource+report.Summary.OnlyTarget)
	for _, row := range report.Rows {
		if row.Status != tableCompareSame {
			rows = append(rows, row)
		}
	}
	return rows
}

func tableCompareTableColumns(report *tableCompareReport) []ui.TableColumn {
	columns := []ui.TableColumn{
		{Title: tr("Source row"), ID: "source-row", Width: 78},
		{Title: tr("Target row"), ID: "target-row", Width: 78},
		{Title: tr("Difference"), ID: "change", Width: 118},
	}
	for _, column := range report.Columns {
		index := strconv.Itoa(column.Index)
		columns = append(columns,
			ui.TableColumn{Title: tableCompareColumnTitle(column, false), ID: "source-" + index, Width: 190},
			ui.TableColumn{Title: tableCompareColumnTitle(column, true), ID: "target-" + index, Width: 190},
		)
	}
	return columns
}

func tableCompareColumnTitle(column tableCompareColumn, target bool) string {
	header := strings.TrimSpace(column.SourceHeader)
	side := tr("Source column")
	if target {
		header = strings.TrimSpace(column.TargetHeader)
		side = tr("Target column")
	}
	if header == "" {
		header = tr("Column") + " " + tableCompareColumnLetters(column.Index+1)
	}
	return side + " · " + header
}

func tableCompareCellView(report *tableCompareReport, row tableCompareRow, column int) {
	switch column {
	case 0:
		if row.SourceRow != 0 {
			ui.Text(strconv.Itoa(row.SourceRow)).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		} else {
			ui.Box()
		}
		return
	case 1:
		if row.TargetRow != 0 {
			ui.Text(strconv.Itoa(row.TargetRow)).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		} else {
			ui.Box()
		}
		return
	case 2:
		ui.Text(tableCompareStatusText(row.Status)).Style(style.FontWeight(style.Semibold),
			style.TextColor(tableCompareStatusColor(row.Status)), style.SingleLine(true))
		return
	}
	dataColumn := (column - 3) / 2
	target := (column-3)%2 == 1
	if dataColumn < 0 || dataColumn >= report.MaxColumns {
		ui.Box()
		return
	}
	values := row.Source
	if target {
		values = row.Target
	}
	value := tableCompareCell(values, dataColumn)
	text := ui.Text(value)
	if tooltip := tableCompareTooltipText(value); tooltip != "" {
		text.Tooltip(tooltip)
	}
	attrs := []style.Attr{style.SingleLine(true)}
	if color, highlight := tableCompareCellHighlight(row, dataColumn, target); highlight {
		attrs = append(attrs, style.Background(color.Alpha(0.14)))
	}
	text.Style(attrs...)
}

func tableCompareTooltipText(value string) string {
	const maxRunes = 4096
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes])
}

func tableCompareCellHighlight(row tableCompareRow, column int, target bool) (style.Color, bool) {
	switch row.Status {
	case tableCompareOnlySource:
		return style.Palette.Danger, !target
	case tableCompareOnlyTarget:
		return style.Palette.Success, target
	case tableCompareChanged:
		if column < len(row.Changed) && row.Changed[column] {
			return style.Palette.Warning, true
		}
	}
	return style.Color{}, false
}

func tableCompareStatusText(status tableCompareStatus) string {
	switch status {
	case tableCompareChanged:
		return tr("Different")
	case tableCompareOnlySource:
		return tr("Only in source")
	case tableCompareOnlyTarget:
		return tr("Only in target")
	default:
		return tr("Same")
	}
}

func tableCompareStatusColor(status tableCompareStatus) style.Color {
	switch status {
	case tableCompareChanged:
		return style.Palette.Warning
	case tableCompareOnlySource:
		return style.Palette.Danger
	case tableCompareOnlyTarget:
		return style.Palette.Success
	default:
		return style.Palette.TextMuted
	}
}

func tableCompareProblemText(problem tableCompareProblem) string {
	switch problem.Kind {
	case tableCompareMissingBoth:
		return tr("Choose a source file and a target file.")
	case tableCompareMissingSource:
		return tr("Choose a source file path.")
	case tableCompareMissingTarget:
		return tr("Choose a target file path.")
	case tableCompareUnsupportedType:
		return tr("Unsupported file type. Choose a CSV, TSV, or XLSX file.")
	case tableCompareFileTooLarge:
		return tr("The file is larger than the 16 MB limit.")
	case tableCompareFileNotFound:
		return tr("Could not find the file.")
	case tableCompareFileIsDirectory:
		return tr("Choose a file instead of a folder.")
	case tableCompareFileNotRegular:
		return tr("Choose a regular local file.")
	case tableCompareFileUnreadable:
		return tr("Could not read the file.")
	case tableCompareInvalidUTF8:
		return tr("The file is not valid UTF-8 text.")
	case tableCompareInvalidControl:
		return tr("The table contains an unsupported text character.")
	case tableCompareCSVParse:
		return trf("Could not parse the CSV or TSV file at line %d, column %d.", problem.Row, problem.Column)
	case tableCompareTooManyRows:
		return tr("The table has more than 100,000 rows.")
	case tableCompareTooManyColumns:
		return tr("The table has more than 2,000 columns.")
	case tableCompareTooManyCells:
		return tr("The table has more than 1,000,000 cells.")
	case tableCompareCellTooLong:
		return tr("A cell is larger than the 1 MB limit.")
	case tableCompareXLSXInvalid:
		return tr("Could not read the XLSX workbook. The file is damaged or unsupported.")
	case tableCompareXLSXUnsafe:
		return tr("The XLSX workbook exceeds safe decompression limits.")
	case tableCompareXLSXExpandedTooLarge:
		return tr("The XLSX workbook expands beyond the 64 MB limit.")
	case tableCompareXLSXNoSheet:
		return tr("The XLSX workbook has no worksheet.")
	case tableCompareKeySpecInvalid:
		return tr("Enter column numbers or header names separated by commas.")
	case tableCompareKeyNotFoundSource:
		return trf("Key column %s was not found in the source table.", problem.Detail)
	case tableCompareKeyNotFoundTarget:
		return trf("Key column %s was not found in the target table.", problem.Detail)
	case tableCompareKeyOutOfRangeSource:
		return trf("Key column %d is out of range for the source table.", problem.Index)
	case tableCompareKeyOutOfRangeTarget:
		return trf("Key column %d is out of range for the target table.", problem.Index)
	case tableCompareChooseSourceFailed:
		return tr("Could not choose the source file.")
	case tableCompareChooseTargetFailed:
		return tr("Could not choose the target file.")
	case tableCompareExportChooseFailed:
		return tr("Could not choose a save location for the merged copy.")
	case tableCompareExportExtension:
		return tr("Choose a .csv, .tsv, or .xlsx filename for the merged copy.")
	case tableCompareExportExists:
		return tr("The destination already exists. Choose a new filename for the merged copy.")
	case tableCompareExportOriginal:
		return tr("The merged copy cannot replace the source or target file.")
	case tableCompareExportCreateFailed:
		return tr("Could not create the merged copy.")
	case tableCompareExportWriteFailed:
		return tr("Could not write the merged copy.")
	case tableCompareReturnUnavailable:
		return tr("Return is unavailable in this window.")
	default:
		return ""
	}
}
