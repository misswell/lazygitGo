package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	tableCompareFileLimitBytes     int64 = 16 << 20
	tableCompareExpandedLimitBytes int64 = 64 << 20
	tableCompareXMLLimitBytes      int64 = 64 << 20
	tableCompareMaxRows                  = 100_000
	tableCompareMaxColumns               = 2_000
	tableCompareMaxCells                 = 1_000_000
	tableCompareMaxCellBytes             = 1 << 20
	tableCompareMaxZipEntries            = 4_096
	tableCompareMaxKeyColumns            = 32
)

type tableCompareFormat uint8

const (
	tableCompareFormatNone tableCompareFormat = iota
	tableCompareFormatCSV
	tableCompareFormatTSV
	tableCompareFormatXLSX
)

func (f tableCompareFormat) extension() string {
	switch f {
	case tableCompareFormatCSV:
		return ".csv"
	case tableCompareFormatTSV:
		return ".tsv"
	case tableCompareFormatXLSX:
		return ".xlsx"
	default:
		return ""
	}
}

func tableCompareFormatForPath(name string) tableCompareFormat {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(name))) {
	case ".csv":
		return tableCompareFormatCSV
	case ".tsv":
		return tableCompareFormatTSV
	case ".xlsx":
		return tableCompareFormatXLSX
	default:
		return tableCompareFormatNone
	}
}

type tableCompareProblemKind uint8

const (
	tableCompareProblemNone tableCompareProblemKind = iota
	tableCompareMissingBoth
	tableCompareMissingSource
	tableCompareMissingTarget
	tableCompareUnsupportedType
	tableCompareFileTooLarge
	tableCompareFileNotFound
	tableCompareFileIsDirectory
	tableCompareFileNotRegular
	tableCompareFileUnreadable
	tableCompareInvalidUTF8
	tableCompareInvalidControl
	tableCompareCSVParse
	tableCompareTooManyRows
	tableCompareTooManyColumns
	tableCompareTooManyCells
	tableCompareCellTooLong
	tableCompareXLSXInvalid
	tableCompareXLSXUnsafe
	tableCompareXLSXExpandedTooLarge
	tableCompareXLSXNoSheet
	tableCompareKeySpecInvalid
	tableCompareKeyNotFoundSource
	tableCompareKeyNotFoundTarget
	tableCompareKeyOutOfRangeSource
	tableCompareKeyOutOfRangeTarget
	tableCompareChooseSourceFailed
	tableCompareChooseTargetFailed
	tableCompareExportChooseFailed
	tableCompareExportExtension
	tableCompareExportExists
	tableCompareExportOriginal
	tableCompareExportCreateFailed
	tableCompareExportWriteFailed
	tableCompareReturnUnavailable
)

type tableCompareProblem struct {
	Kind   tableCompareProblemKind
	Detail string
	Index  int
	Row    int
	Column int
}

func tableCompareProblemAt(kind tableCompareProblemKind) tableCompareProblem {
	return tableCompareProblem{Kind: kind}
}

type tableCompareTable struct {
	Path       string
	Format     tableCompareFormat
	Rows       [][]string
	MaxColumns int
}

type tableCompareOptions struct {
	FirstRowHeader  bool
	KeyColumns      string
	IgnoreCase      bool
	TrimSpace       bool
	IgnoreEmptyRows bool
}

type tableCompareStatus uint8

const (
	tableCompareSame tableCompareStatus = iota
	tableCompareChanged
	tableCompareOnlySource
	tableCompareOnlyTarget
)

type tableCompareColumn struct {
	Index         int
	SourceHeader  string
	TargetHeader  string
	HeaderDiffers bool
}

type tableCompareRow struct {
	Index     int
	SourceRow int
	TargetRow int
	Status    tableCompareStatus
	Source    []string
	Target    []string
	Changed   []bool
	CellDiffs int
}

type tableCompareSummary struct {
	Rows              int
	Unchanged         int
	Changed           int
	OnlySource        int
	OnlyTarget        int
	CellDifferences   int
	HeaderDifferences int
}

type tableCompareReport struct {
	SourcePath       string
	TargetPath       string
	SourceFormat     tableCompareFormat
	TargetFormat     tableCompareFormat
	Options          tableCompareOptions
	Columns          []tableCompareColumn
	Rows             []tableCompareRow
	Summary          tableCompareSummary
	SourceRowCount   int
	TargetRowCount   int
	SourceColCount   int
	TargetColCount   int
	MaxColumns       int
	FirstRowIsHeader bool
}

func tableCompareCell(row []string, column int) string {
	if column < 0 || column >= len(row) {
		return ""
	}
	return row[column]
}

func tableCompareNormalizedCell(value string, options tableCompareOptions) string {
	if options.TrimSpace {
		value = strings.TrimSpace(value)
	}
	if options.IgnoreCase {
		value = strings.ToLower(value)
	}
	return value
}

func tableCompareTextIsValid(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		switch r {
		case '\t', '\n', '\r':
			continue
		}
		if r < 0x20 || r == 0x7f || r == 0xfffe || r == 0xffff {
			return false
		}
	}
	return true
}

func loadTableCompareTable(ctx context.Context, path string) (*tableCompareTable, tableCompareProblem) {
	format := tableCompareFormatForPath(path)
	if format == tableCompareFormatNone {
		return nil, tableCompareProblemAt(tableCompareUnsupportedType)
	}
	file, err := os.Open(path)
	if err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			return nil, tableCompareProblemAt(tableCompareFileNotFound)
		case errors.Is(err, os.ErrPermission):
			return nil, tableCompareProblemAt(tableCompareFileUnreadable)
		default:
			return nil, tableCompareProblemAt(tableCompareFileUnreadable)
		}
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, tableCompareProblemAt(tableCompareFileUnreadable)
	}
	if info.IsDir() {
		return nil, tableCompareProblemAt(tableCompareFileIsDirectory)
	}
	if !info.Mode().IsRegular() {
		return nil, tableCompareProblemAt(tableCompareFileNotRegular)
	}
	if info.Size() > tableCompareFileLimitBytes {
		return nil, tableCompareProblemAt(tableCompareFileTooLarge)
	}

	switch format {
	case tableCompareFormatCSV:
		return loadTableCompareDelimited(ctx, path, format, ',')
	case tableCompareFormatTSV:
		return loadTableCompareDelimited(ctx, path, format, '\t')
	case tableCompareFormatXLSX:
		return loadTableCompareXLSX(ctx, file, path, info.Size())
	default:
		return nil, tableCompareProblemAt(tableCompareUnsupportedType)
	}
}

func loadTableCompareDelimited(ctx context.Context, path string, format tableCompareFormat, delimiter rune) (*tableCompareTable, tableCompareProblem) {
	file, err := os.Open(path)
	if err != nil {
		return nil, tableCompareProblemAt(tableCompareFileUnreadable)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, tableCompareFileLimitBytes+1))
	if err != nil {
		return nil, tableCompareProblemAt(tableCompareFileUnreadable)
	}
	if int64(len(data)) > tableCompareFileLimitBytes {
		return nil, tableCompareProblemAt(tableCompareFileTooLarge)
	}
	if bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) {
		data = data[3:]
	}
	if !utf8.Valid(data) {
		return nil, tableCompareProblemAt(tableCompareInvalidUTF8)
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = false
	reader.TrimLeadingSpace = false
	reader.ReuseRecord = false

	rows := make([][]string, 0, 64)
	maxColumns := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, tableCompareProblemAt(tableCompareProblemNone)
		}
		record, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			problem := tableCompareProblem{Kind: tableCompareCSVParse, Row: len(rows) + 1, Column: 1}
			var parseErr *csv.ParseError
			if errors.As(readErr, &parseErr) {
				problem.Row = parseErr.Line
				problem.Column = parseErr.Column
			}
			return nil, problem
		}
		if len(rows) >= tableCompareMaxRows {
			return nil, tableCompareProblemAt(tableCompareTooManyRows)
		}
		if len(record) > tableCompareMaxColumns {
			return nil, tableCompareProblemAt(tableCompareTooManyColumns)
		}
		for _, cell := range record {
			if len(cell) > tableCompareMaxCellBytes {
				return nil, tableCompareProblemAt(tableCompareCellTooLong)
			}
			if !tableCompareTextIsValid(cell) {
				return nil, tableCompareProblemAt(tableCompareInvalidControl)
			}
		}
		rows = append(rows, record)
		if len(record) > maxColumns {
			maxColumns = len(record)
		}
		if int64(len(rows))*int64(maxColumns) > tableCompareMaxCells {
			return nil, tableCompareProblemAt(tableCompareTooManyCells)
		}
	}
	return &tableCompareTable{
		Path:       path,
		Format:     format,
		Rows:       rows,
		MaxColumns: maxColumns,
	}, tableCompareProblem{}
}

type tableCompareRecord struct {
	Number int
	Values []string
}

func tableCompareRecords(table *tableCompareTable, options tableCompareOptions) (header []string, rows []tableCompareRecord) {
	if len(table.Rows) == 0 {
		return nil, nil
	}
	start := 0
	if options.FirstRowHeader {
		header = table.Rows[0]
		start = 1
	}
	rows = make([]tableCompareRecord, 0, len(table.Rows)-start)
	for index := start; index < len(table.Rows); index++ {
		values := table.Rows[index]
		if options.IgnoreEmptyRows && tableCompareRowIsEmpty(values) {
			continue
		}
		rows = append(rows, tableCompareRecord{Number: index + 1, Values: values})
	}
	return header, rows
}

func tableCompareRowIsEmpty(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func compareTableCompareTables(ctx context.Context, source, target *tableCompareTable, options tableCompareOptions) (*tableCompareReport, tableCompareProblem) {
	if source == nil || target == nil {
		return nil, tableCompareProblemAt(tableCompareUnsupportedType)
	}
	sourceHeader, sourceRows := tableCompareRecords(source, options)
	targetHeader, targetRows := tableCompareRecords(target, options)
	maxColumns := max(source.MaxColumns, target.MaxColumns)
	columns := make([]tableCompareColumn, maxColumns)
	headerDifferences := 0
	for index := 0; index < maxColumns; index++ {
		column := tableCompareColumn{
			Index:        index,
			SourceHeader: tableCompareCell(sourceHeader, index),
			TargetHeader: tableCompareCell(targetHeader, index),
		}
		if options.FirstRowHeader {
			column.HeaderDiffers = tableCompareNormalizedCell(column.SourceHeader, options) !=
				tableCompareNormalizedCell(column.TargetHeader, options)
			if column.HeaderDiffers {
				headerDifferences++
			}
		}
		columns[index] = column
	}

	sourceKey, problem := tableCompareResolveKeys(sourceHeader, maxColumns, source.MaxColumns, options.KeyColumns, options.FirstRowHeader, true)
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}
	targetKey, problem := tableCompareResolveKeys(targetHeader, maxColumns, target.MaxColumns, options.KeyColumns, options.FirstRowHeader, false)
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}

	report := &tableCompareReport{
		SourcePath:       source.Path,
		TargetPath:       target.Path,
		SourceFormat:     source.Format,
		TargetFormat:     target.Format,
		Options:          options,
		Columns:          columns,
		SourceRowCount:   len(sourceRows),
		TargetRowCount:   len(targetRows),
		SourceColCount:   source.MaxColumns,
		TargetColCount:   target.MaxColumns,
		MaxColumns:       maxColumns,
		FirstRowIsHeader: options.FirstRowHeader && (len(source.Rows) > 0 || len(target.Rows) > 0),
	}

	appendRow := func(sourceRecord, targetRecord *tableCompareRecord) (tableCompareRow, bool) {
		row := tableCompareRow{Index: len(report.Rows), Changed: make([]bool, maxColumns)}
		if sourceRecord != nil {
			row.SourceRow = sourceRecord.Number
			row.Source = sourceRecord.Values
		}
		if targetRecord != nil {
			row.TargetRow = targetRecord.Number
			row.Target = targetRecord.Values
		}
		switch {
		case sourceRecord != nil && targetRecord != nil:
			equal := true
			for column := 0; column < maxColumns; column++ {
				sourceCell := tableCompareCell(row.Source, column)
				targetCell := tableCompareCell(row.Target, column)
				if tableCompareNormalizedCell(sourceCell, options) == tableCompareNormalizedCell(targetCell, options) {
					continue
				}
				equal = false
				row.Changed[column] = true
				row.CellDiffs++
			}
			if equal {
				row.Status = tableCompareSame
				report.Summary.Unchanged++
			} else {
				row.Status = tableCompareChanged
				report.Summary.Changed++
				report.Summary.CellDifferences += row.CellDiffs
			}
		case sourceRecord != nil:
			row.Status = tableCompareOnlySource
			report.Summary.OnlySource++
			report.Summary.CellDifferences += tableCompareNonEmptyCellCount(row.Source, maxColumns, options)
		case targetRecord != nil:
			row.Status = tableCompareOnlyTarget
			report.Summary.OnlyTarget++
			report.Summary.CellDifferences += tableCompareNonEmptyCellCount(row.Target, maxColumns, options)
		default:
			return row, false
		}
		report.Rows = append(report.Rows, row)
		return row, true
	}

	if len(sourceKey) == 0 && len(targetKey) == 0 {
		length := max(len(sourceRows), len(targetRows))
		for index := 0; index < length; index++ {
			if index&255 == 0 && ctx.Err() != nil {
				return nil, tableCompareProblemAt(tableCompareProblemNone)
			}
			var sourceRecord, targetRecord *tableCompareRecord
			if index < len(sourceRows) {
				sourceRecord = &sourceRows[index]
			}
			if index < len(targetRows) {
				targetRecord = &targetRows[index]
			}
			appendRow(sourceRecord, targetRecord)
		}
	} else {
		targetSlots := make(map[string][]int, len(targetRows))
		for index, record := range targetRows {
			key := tableCompareRecordKey(record.Values, targetKey, options)
			targetSlots[key] = append(targetSlots[key], index)
		}
		cursor := make(map[string]int, len(targetSlots))
		usedTarget := make([]bool, len(targetRows))
		for index := range sourceRows {
			if index&255 == 0 && ctx.Err() != nil {
				return nil, tableCompareProblemAt(tableCompareProblemNone)
			}
			sourceRecord := &sourceRows[index]
			key := tableCompareRecordKey(sourceRecord.Values, sourceKey, options)
			slots := targetSlots[key]
			at := cursor[key]
			if at < len(slots) {
				targetIndex := slots[at]
				cursor[key] = at + 1
				usedTarget[targetIndex] = true
				appendRow(sourceRecord, &targetRows[targetIndex])
			} else {
				appendRow(sourceRecord, nil)
			}
		}
		for index := range targetRows {
			if index&255 == 0 && ctx.Err() != nil {
				return nil, tableCompareProblemAt(tableCompareProblemNone)
			}
			if !usedTarget[index] {
				appendRow(nil, &targetRows[index])
			}
		}
	}

	report.Summary.Rows = len(report.Rows)
	report.Summary.HeaderDifferences = headerDifferences
	return report, tableCompareProblem{}
}

func tableCompareNonEmptyCellCount(row []string, columns int, options tableCompareOptions) int {
	count := 0
	for column := 0; column < columns; column++ {
		if tableCompareNormalizedCell(tableCompareCell(row, column), options) != "" {
			count++
		}
	}
	return count
}

func tableCompareResolveKeys(header []string, maxColumns, tableColumns int, spec string, hasHeader, source bool) ([]int, tableCompareProblem) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, tableCompareProblem{}
	}
	tokens := strings.Split(spec, ",")
	if len(tokens) > tableCompareMaxKeyColumns {
		return nil, tableCompareProblemAt(tableCompareKeySpecInvalid)
	}
	keys := make([]int, 0, len(tokens))
	seen := make(map[int]bool, len(tokens))
	for _, raw := range tokens {
		token := strings.TrimSpace(raw)
		if token == "" {
			return nil, tableCompareProblemAt(tableCompareKeySpecInvalid)
		}
		column := -1
		if number, err := strconv.Atoi(token); err == nil {
			if number <= 0 {
				return nil, tableCompareProblemAt(tableCompareKeySpecInvalid)
			}
			column = number - 1
			if column >= tableColumns || column >= maxColumns {
				kind := tableCompareKeyOutOfRangeTarget
				if source {
					kind = tableCompareKeyOutOfRangeSource
				}
				return nil, tableCompareProblem{Kind: kind, Index: number}
			}
		} else {
			if !hasHeader {
				return nil, tableCompareProblemAt(tableCompareKeySpecInvalid)
			}
			for index := 0; index < tableColumns && index < len(header); index++ {
				if strings.EqualFold(strings.TrimSpace(header[index]), token) {
					column = index
					break
				}
			}
			if column < 0 {
				kind := tableCompareKeyNotFoundTarget
				if source {
					kind = tableCompareKeyNotFoundSource
				}
				return nil, tableCompareProblem{Kind: kind, Detail: token}
			}
		}
		if !seen[column] {
			seen[column] = true
			keys = append(keys, column)
		}
	}
	return keys, tableCompareProblem{}
}

func tableCompareRecordKey(row []string, columns []int, options tableCompareOptions) string {
	var key strings.Builder
	for _, column := range columns {
		value := tableCompareNormalizedCell(tableCompareCell(row, column), options)
		key.WriteString(strconv.Itoa(len(value)))
		key.WriteByte(':')
		key.WriteString(value)
		key.WriteByte('|')
	}
	return key.String()
}

func tableCompareColumnLetters(number int) string {
	if number <= 0 {
		return ""
	}
	var letters []byte
	for number > 0 {
		number--
		letters = append(letters, byte('A'+number%26))
		number /= 26
	}
	for left, right := 0, len(letters)-1; left < right; left, right = left+1, right-1 {
		letters[left], letters[right] = letters[right], letters[left]
	}
	return string(letters)
}

func tableCompareMergedRows(report *tableCompareReport, preferTarget bool) [][]string {
	if report == nil {
		return nil
	}
	rows := make([][]string, 0, len(report.Rows)+1)
	if report.FirstRowIsHeader {
		header := make([]string, report.MaxColumns)
		for column, item := range report.Columns {
			sourceValue := item.SourceHeader
			targetValue := item.TargetHeader
			switch {
			case strings.TrimSpace(sourceValue) == "" && strings.TrimSpace(targetValue) != "":
				header[column] = targetValue
			case item.HeaderDiffers && preferTarget:
				header[column] = targetValue
			default:
				header[column] = sourceValue
			}
		}
		rows = append(rows, header)
	}
	for _, row := range report.Rows {
		merged := make([]string, report.MaxColumns)
		for column := 0; column < report.MaxColumns; column++ {
			sourceValue := tableCompareCell(row.Source, column)
			targetValue := tableCompareCell(row.Target, column)
			sourceNormalized := tableCompareNormalizedCell(sourceValue, report.Options)
			targetNormalized := tableCompareNormalizedCell(targetValue, report.Options)
			switch {
			case sourceNormalized == "" && targetNormalized != "":
				merged[column] = targetValue
			case targetNormalized == "" && sourceNormalized != "":
				merged[column] = sourceValue
			case sourceNormalized != targetNormalized && preferTarget:
				merged[column] = targetValue
			default:
				merged[column] = sourceValue
			}
		}
		rows = append(rows, merged)
	}
	return rows
}

func exportTableCompareMerged(ctx context.Context, destination string, report *tableCompareReport, preferTarget bool) tableCompareProblem {
	if report == nil {
		return tableCompareProblemAt(tableCompareExportWriteFailed)
	}
	destination = filepath.Clean(expandHome(strings.TrimSpace(destination)))
	format := tableCompareFormatForPath(destination)
	if format == tableCompareFormatNone {
		return tableCompareProblemAt(tableCompareExportExtension)
	}
	if destination == "." || destination == "" {
		return tableCompareProblemAt(tableCompareExportCreateFailed)
	}
	source := filepath.Clean(expandHome(strings.TrimSpace(report.SourcePath)))
	target := filepath.Clean(expandHome(strings.TrimSpace(report.TargetPath)))
	if tableCompareSamePath(destination, source) || tableCompareSamePath(destination, target) {
		return tableCompareProblemAt(tableCompareExportOriginal)
	}
	if _, err := os.Lstat(destination); err == nil {
		return tableCompareProblemAt(tableCompareExportExists)
	} else if !errors.Is(err, os.ErrNotExist) {
		return tableCompareProblemAt(tableCompareExportCreateFailed)
	}
	if err := ctx.Err(); err != nil {
		return tableCompareProblemAt(tableCompareProblemNone)
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return tableCompareProblemAt(tableCompareExportExists)
		}
		return tableCompareProblemAt(tableCompareExportCreateFailed)
	}
	keep := false
	defer func() {
		_ = file.Close()
		if !keep {
			_ = os.Remove(destination)
		}
	}()
	rows := tableCompareMergedRows(report, preferTarget)
	var writeErr error
	switch format {
	case tableCompareFormatCSV:
		writeErr = writeTableCompareDelimited(ctx, file, rows, ',')
	case tableCompareFormatTSV:
		writeErr = writeTableCompareDelimited(ctx, file, rows, '\t')
	case tableCompareFormatXLSX:
		writeErr = writeTableCompareXLSX(ctx, file, rows)
	default:
		return tableCompareProblemAt(tableCompareExportExtension)
	}
	if writeErr != nil {
		if ctx.Err() != nil {
			return tableCompareProblemAt(tableCompareProblemNone)
		}
		return tableCompareProblemAt(tableCompareExportWriteFailed)
	}
	if err := file.Sync(); err != nil {
		return tableCompareProblemAt(tableCompareExportWriteFailed)
	}
	if err := file.Close(); err != nil {
		return tableCompareProblemAt(tableCompareExportWriteFailed)
	}
	keep = true
	return tableCompareProblem{}
}

func tableCompareSamePath(left, right string) bool {
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	if leftErr == nil {
		left = leftAbs
	}
	if rightErr == nil {
		right = rightAbs
	}
	if resolved, err := filepath.EvalSymlinks(left); err == nil {
		left = resolved
	}
	if resolved, err := filepath.EvalSymlinks(right); err == nil {
		right = resolved
	}
	left = filepath.Clean(left)
	right = filepath.Clean(right)
	if left == right {
		return true
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(left, right)
	}
	return false
}

func writeTableCompareDelimited(ctx context.Context, out io.Writer, rows [][]string, delimiter rune) error {
	writer := csv.NewWriter(out)
	writer.Comma = delimiter
	for index, row := range rows {
		if index&255 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
