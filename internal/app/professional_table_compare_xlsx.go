package app

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

var errTableCompareEntryTooLarge = errors.New("table compare entry exceeds limit")

type tableCompareLimitedWriter struct {
	w         io.Writer
	remaining int64
}

func (w *tableCompareLimitedWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.remaining {
		return 0, errTableCompareEntryTooLarge
	}
	n, err := w.w.Write(data)
	w.remaining -= int64(n)
	return n, err
}

type tableCompareXLSXArchive struct {
	files     map[string]*zip.File
	remaining int64
}

func newTableCompareXLSXArchive(reader *zip.Reader) (*tableCompareXLSXArchive, tableCompareProblem) {
	if len(reader.File) > tableCompareMaxZipEntries {
		return nil, tableCompareProblemAt(tableCompareXLSXUnsafe)
	}
	archive := &tableCompareXLSXArchive{
		files:     make(map[string]*zip.File, len(reader.File)),
		remaining: tableCompareExpandedLimitBytes,
	}
	var declared uint64
	for _, entry := range reader.File {
		name := strings.ReplaceAll(entry.Name, "\\", "/")
		if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\x00') {
			return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		for _, part := range strings.Split(name, "/") {
			if part == ".." {
				return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
		clean := path.Clean(name)
		if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
			return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		if entry.Flags&0x1 != 0 {
			return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		if entry.UncompressedSize64 > uint64(tableCompareExpandedLimitBytes) {
			return nil, tableCompareProblemAt(tableCompareXLSXUnsafe)
		}
		if declared > uint64(tableCompareExpandedLimitBytes)-entry.UncompressedSize64 {
			return nil, tableCompareProblemAt(tableCompareXLSXUnsafe)
		}
		declared += entry.UncompressedSize64
		if strings.HasSuffix(name, "/") {
			continue
		}
		if _, exists := archive.files[clean]; exists {
			return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		archive.files[clean] = entry
	}
	return archive, tableCompareProblem{}
}

func readTableCompareZipEntryLimited(reader io.Reader, limit int64) ([]byte, error) {
	if limit < 0 {
		return nil, errTableCompareEntryTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errTableCompareEntryTooLarge
	}
	return data, nil
}

func (a *tableCompareXLSXArchive) read(name string) ([]byte, bool, tableCompareProblem) {
	entry := a.files[name]
	if entry == nil {
		return nil, false, tableCompareProblem{}
	}
	if entry.UncompressedSize64 > uint64(tableCompareXMLLimitBytes) {
		return nil, true, tableCompareProblemAt(tableCompareXLSXUnsafe)
	}
	if entry.UncompressedSize64 > uint64(a.remaining) {
		return nil, true, tableCompareProblemAt(tableCompareXLSXExpandedTooLarge)
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, true, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	defer reader.Close()
	limit := min(tableCompareXMLLimitBytes, a.remaining)
	data, err := readTableCompareZipEntryLimited(reader, limit)
	if err != nil {
		if errors.Is(err, errTableCompareEntryTooLarge) {
			if limit < tableCompareXMLLimitBytes {
				return nil, true, tableCompareProblemAt(tableCompareXLSXExpandedTooLarge)
			}
			return nil, true, tableCompareProblemAt(tableCompareXLSXUnsafe)
		}
		return nil, true, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	a.remaining -= int64(len(data))
	return data, true, tableCompareProblem{}
}

func loadTableCompareXLSX(ctx context.Context, file *os.File, filePath string, size int64) (*tableCompareTable, tableCompareProblem) {
	reader, err := zip.NewReader(file, size)
	if err != nil {
		return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	archive, problem := newTableCompareXLSXArchive(reader)
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}
	if ctx.Err() != nil {
		return nil, tableCompareProblem{}
	}

	workbookData, found, problem := archive.read("xl/workbook.xml")
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}
	if !found {
		return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	_, relationID, problem := parseTableCompareWorkbook(workbookData)
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}

	sheetPath := ""
	if relationID != "" {
		relsData, found, relProblem := archive.read("xl/_rels/workbook.xml.rels")
		if relProblem.Kind != tableCompareProblemNone {
			return nil, relProblem
		}
		if found {
			target, matched, relProblem := parseTableCompareRelationships(relsData, relationID)
			if relProblem.Kind != tableCompareProblemNone {
				return nil, relProblem
			}
			if matched {
				resolved, pathProblem := resolveTableCompareXLSXTarget(target)
				if pathProblem.Kind != tableCompareProblemNone {
					return nil, pathProblem
				}
				sheetPath = resolved
			}
		}
	}
	if sheetPath == "" {
		sheetPath = tableCompareFallbackXLSXSheet(archive.files)
	}
	if sheetPath == "" {
		return nil, tableCompareProblemAt(tableCompareXLSXNoSheet)
	}
	if _, exists := archive.files[sheetPath]; !exists {
		return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
	}

	var sharedStrings []string
	if sharedData, found, sharedProblem := archive.read("xl/sharedStrings.xml"); sharedProblem.Kind != tableCompareProblemNone {
		return nil, sharedProblem
	} else if found {
		sharedStrings, sharedProblem = parseTableCompareSharedStrings(sharedData)
		if sharedProblem.Kind != tableCompareProblemNone {
			return nil, sharedProblem
		}
	}
	sheetData, found, sheetProblem := archive.read(sheetPath)
	if sheetProblem.Kind != tableCompareProblemNone {
		return nil, sheetProblem
	}
	if !found {
		return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	rows, maxColumns, problem := parseTableCompareWorksheet(ctx, sheetData, sharedStrings)
	if problem.Kind != tableCompareProblemNone {
		return nil, problem
	}
	return &tableCompareTable{
		Path:       filePath,
		Format:     tableCompareFormatXLSX,
		Rows:       rows,
		MaxColumns: maxColumns,
	}, tableCompareProblem{}
}

func newTableCompareXMLDecoder(data []byte) *xml.Decoder {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	return decoder
}

func tableCompareRejectXMLDirective(token xml.Token) bool {
	_, directive := token.(xml.Directive)
	return directive
}

func tableCompareXMLDepthInvalid(depth int) bool {
	return depth > 64
}

func parseTableCompareWorkbook(data []byte) (string, string, tableCompareProblem) {
	decoder := newTableCompareXMLDecoder(data)
	depth, sheetsDepth := 0, 0
	rootSeen, foundSheet := false, false
	sheetName, relationID := "", ""
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil || tableCompareRejectXMLDirective(token) {
			return "", "", tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return "", "", tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			if depth == 1 {
				if value.Name.Local != "workbook" {
					return "", "", tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				rootSeen = true
				continue
			}
			if sheetsDepth == 0 && value.Name.Local == "sheets" {
				sheetsDepth = depth
				continue
			}
			if !foundSheet && sheetsDepth > 0 && depth == sheetsDepth+1 && value.Name.Local == "sheet" {
				name, id := "", ""
				for _, attribute := range value.Attr {
					switch attribute.Name.Local {
					case "name":
						name = attribute.Value
					case "id":
						id = attribute.Value
					}
				}
				sheetName, relationID = name, id
				foundSheet = true
			}
		case xml.EndElement:
			if sheetsDepth > 0 && depth == sheetsDepth {
				sheetsDepth = 0
			}
			depth--
			if depth < 0 {
				return "", "", tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
	if !rootSeen || depth != 0 {
		return "", "", tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	if !foundSheet {
		return "", "", tableCompareProblemAt(tableCompareXLSXNoSheet)
	}
	return sheetName, relationID, tableCompareProblem{}
}

func parseTableCompareRelationships(data []byte, wanted string) (string, bool, tableCompareProblem) {
	decoder := newTableCompareXMLDecoder(data)
	depth := 0
	target, targetMode := "", ""
	rootSeen, found := false, false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil || tableCompareRejectXMLDirective(token) {
			return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			if depth == 1 {
				if value.Name.Local != "Relationships" {
					return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				rootSeen = true
				continue
			}
			if depth != 2 || value.Name.Local != "Relationship" {
				continue
			}
			id, currentTarget, currentMode := "", "", ""
			for _, attribute := range value.Attr {
				switch attribute.Name.Local {
				case "Id":
					id = attribute.Value
				case "Target":
					currentTarget = attribute.Value
				case "TargetMode":
					currentMode = attribute.Value
				}
			}
			if id == wanted {
				if found {
					return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				found = true
				target, targetMode = currentTarget, currentMode
			}
		case xml.EndElement:
			depth--
			if depth < 0 {
				return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
	if !rootSeen || depth != 0 {
		return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	if !found {
		return "", false, tableCompareProblem{}
	}
	if strings.EqualFold(targetMode, "External") {
		return "", false, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return target, true, tableCompareProblem{}
}

func resolveTableCompareXLSXTarget(target string) (string, tableCompareProblem) {
	target = strings.ReplaceAll(strings.TrimSpace(target), "\\", "/")
	if target == "" || strings.ContainsRune(target, ':') || strings.ContainsRune(target, '\x00') {
		return "", tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	for _, part := range strings.Split(target, "/") {
		if part == ".." {
			return "", tableCompareProblemAt(tableCompareXLSXInvalid)
		}
	}
	if strings.HasPrefix(target, "/") {
		target = strings.TrimPrefix(target, "/")
	} else {
		target = path.Join("xl", target)
	}
	clean := path.Clean(target)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return clean, tableCompareProblem{}
}

func tableCompareFallbackXLSXSheet(files map[string]*zip.File) string {
	const preferred = "xl/worksheets/sheet1.xml"
	if _, exists := files[preferred]; exists {
		return preferred
	}
	names := make([]string, 0)
	for name := range files {
		if strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml") &&
			!strings.Contains(strings.TrimPrefix(name, "xl/worksheets/"), "/") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return names[0]
}

func parseTableCompareSharedStrings(data []byte) ([]string, tableCompareProblem) {
	decoder := newTableCompareXMLDecoder(data)
	depth, stringDepth, textDepth, phoneticDepth := 0, 0, 0, 0
	rootSeen, inString := false, false
	var current strings.Builder
	values := make([]string, 0, 128)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil || tableCompareRejectXMLDirective(token) {
			return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			if depth == 1 {
				if value.Name.Local != "sst" {
					return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				rootSeen = true
			}
			switch value.Name.Local {
			case "si":
				if inString {
					return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				inString = true
				stringDepth = depth
				current.Reset()
			case "rPh":
				if inString {
					phoneticDepth++
				}
			case "t":
				if inString && phoneticDepth == 0 {
					textDepth++
				}
			}
		case xml.CharData:
			if inString && textDepth > 0 && phoneticDepth == 0 {
				if current.Len()+len(value) > tableCompareMaxCellBytes {
					return nil, tableCompareProblemAt(tableCompareCellTooLong)
				}
				current.Write(value)
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "t":
				if textDepth > 0 {
					textDepth--
				}
			case "rPh":
				if phoneticDepth > 0 {
					phoneticDepth--
				}
			case "si":
				if inString && depth == stringDepth {
					text := current.String()
					if !tableCompareTextIsValid(text) {
						return nil, tableCompareProblemAt(tableCompareInvalidControl)
					}
					if len(values) >= tableCompareMaxCells {
						return nil, tableCompareProblemAt(tableCompareTooManyCells)
					}
					values = append(values, text)
					inString = false
					stringDepth, textDepth, phoneticDepth = 0, 0, 0
				}
			}
			depth--
			if depth < 0 {
				return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
	if !rootSeen || inString || depth != 0 {
		return nil, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return values, tableCompareProblem{}
}

func parseTableCompareCellReference(reference string) (int, int, tableCompareProblem) {
	if reference == "" {
		return -1, 0, tableCompareProblem{}
	}
	index := 0
	column := int64(0)
	for index < len(reference) {
		ch := reference[index]
		if ch >= 'a' && ch <= 'z' {
			ch -= 'a' - 'A'
		}
		if ch < 'A' || ch > 'Z' {
			break
		}
		column = column*26 + int64(ch-'A'+1)
		if column > tableCompareMaxColumns {
			return 0, 0, tableCompareProblemAt(tableCompareTooManyColumns)
		}
		index++
	}
	if index == 0 || index >= len(reference) {
		return 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	row := int64(0)
	for ; index < len(reference); index++ {
		ch := reference[index]
		if ch < '0' || ch > '9' {
			return 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		row = row*10 + int64(ch-'0')
		if row > tableCompareMaxRows {
			return 0, 0, tableCompareProblemAt(tableCompareTooManyRows)
		}
	}
	if row <= 0 {
		return 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return int(column - 1), int(row), tableCompareProblem{}
}

func parseTableCompareXLSXRowNumber(value string) (int, tableCompareProblem) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, tableCompareProblem{}
	}
	number := int64(0)
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		number = number*10 + int64(ch-'0')
		if number > tableCompareMaxRows {
			return 0, tableCompareProblemAt(tableCompareTooManyRows)
		}
	}
	if number <= 0 {
		return 0, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return int(number), tableCompareProblem{}
}

func parseTableCompareXLSXCell(decoder *xml.Decoder, start xml.StartElement, shared []string) (string, int, int, tableCompareProblem) {
	reference, cellType := "", ""
	for _, attribute := range start.Attr {
		switch attribute.Name.Local {
		case "r":
			reference = attribute.Value
		case "t":
			cellType = attribute.Value
		}
	}
	column, row, problem := parseTableCompareCellReference(reference)
	if problem.Kind != tableCompareProblemNone {
		return "", 0, 0, problem
	}

	var raw, inline strings.Builder
	depth := 1
	inValue, inInline, inText, phoneticDepth := false, false, false, 0
	for {
		token, err := decoder.Token()
		if err != nil || tableCompareRejectXMLDirective(token) {
			return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			switch value.Name.Local {
			case "v":
				inValue = true
			case "is":
				inInline = true
			case "rPh":
				if inInline {
					phoneticDepth++
				}
			case "t":
				if inInline && phoneticDepth == 0 {
					inText = true
				}
			}
		case xml.CharData:
			if inValue {
				if raw.Len()+len(value) > tableCompareMaxCellBytes {
					return "", 0, 0, tableCompareProblemAt(tableCompareCellTooLong)
				}
				raw.Write(value)
			} else if inText && phoneticDepth == 0 {
				if inline.Len()+len(value) > tableCompareMaxCellBytes {
					return "", 0, 0, tableCompareProblemAt(tableCompareCellTooLong)
				}
				inline.Write(value)
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "v":
				inValue = false
			case "t":
				if inText {
					inText = false
				}
			case "rPh":
				if phoneticDepth > 0 {
					phoneticDepth--
				}
			case "is":
				inInline = false
			}
			depth--
			if depth == 0 {
				text := ""
				switch cellType {
				case "", "n", "str", "e", "d":
					text = raw.String()
				case "s":
					indexText := strings.TrimSpace(raw.String())
					if indexText == "" {
						text = ""
					} else {
						index, convErr := strconv.Atoi(indexText)
						if convErr != nil || index < 0 || index >= len(shared) {
							return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
						}
						text = shared[index]
					}
				case "inlineStr":
					text = inline.String()
				case "b":
					switch strings.ToLower(strings.TrimSpace(raw.String())) {
					case "":
						text = ""
					case "1", "true":
						text = "TRUE"
					case "0", "false":
						text = "FALSE"
					default:
						return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
					}
				default:
					return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				if len(text) > tableCompareMaxCellBytes {
					return "", 0, 0, tableCompareProblemAt(tableCompareCellTooLong)
				}
				if !tableCompareTextIsValid(text) {
					return "", 0, 0, tableCompareProblemAt(tableCompareInvalidControl)
				}
				return text, column, row, tableCompareProblem{}
			}
			if depth < 0 {
				return "", 0, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
}

func parseTableCompareXLSXRow(decoder *xml.Decoder, start xml.StartElement, defaultRow int, shared []string) (int, []string, tableCompareProblem) {
	explicitRow := 0
	for _, attribute := range start.Attr {
		if attribute.Name.Local == "r" {
			value, problem := parseTableCompareXLSXRowNumber(attribute.Value)
			if problem.Kind != tableCompareProblemNone {
				return 0, nil, problem
			}
			explicitRow = value
		}
	}
	rowNumber := explicitRow
	cells := make([]string, 0, 8)
	seenColumns := make(map[int]bool)
	nextColumn := 0
	depth := 1
	for {
		token, err := decoder.Token()
		if err != nil || tableCompareRejectXMLDirective(token) {
			return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			if depth == 2 && value.Name.Local == "c" {
				text, column, referenceRow, problem := parseTableCompareXLSXCell(decoder, value, shared)
				depth--
				if problem.Kind != tableCompareProblemNone {
					return 0, nil, problem
				}
				if column < 0 {
					column = nextColumn
				}
				if column >= tableCompareMaxColumns {
					return 0, nil, tableCompareProblemAt(tableCompareTooManyColumns)
				}
				if referenceRow != 0 {
					if rowNumber != 0 && rowNumber != referenceRow {
						return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
					}
					rowNumber = referenceRow
				}
				if seenColumns[column] {
					return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				seenColumns[column] = true
				for len(cells) <= column {
					cells = append(cells, "")
				}
				cells[column] = text
				if nextColumn <= column {
					nextColumn = column + 1
				}
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				if rowNumber == 0 {
					rowNumber = defaultRow
				}
				if rowNumber <= 0 || rowNumber > tableCompareMaxRows {
					if rowNumber > tableCompareMaxRows {
						return 0, nil, tableCompareProblemAt(tableCompareTooManyRows)
					}
					return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				return rowNumber, cells, tableCompareProblem{}
			}
			if depth < 0 {
				return 0, nil, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
}

func parseTableCompareWorksheet(ctx context.Context, data []byte, shared []string) ([][]string, int, tableCompareProblem) {
	decoder := newTableCompareXMLDecoder(data)
	depth, sheetDataDepth := 0, 0
	rootSeen := false
	rows := make([][]string, 0, 64)
	seenRows := make(map[int]bool)
	maxColumns := 0
	lastRow := 0
	rowCount := 0
	for {
		if rowCount&255 == 0 && ctx.Err() != nil {
			return nil, 0, tableCompareProblem{}
		}
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil || tableCompareRejectXMLDirective(token) {
			return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
		}
		switch value := token.(type) {
		case xml.StartElement:
			depth++
			if tableCompareXMLDepthInvalid(depth) {
				return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
			if depth == 1 {
				if value.Name.Local != "worksheet" {
					return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				rootSeen = true
				continue
			}
			if sheetDataDepth == 0 && value.Name.Local == "sheetData" {
				sheetDataDepth = depth
				continue
			}
			if sheetDataDepth > 0 && depth == sheetDataDepth+1 && value.Name.Local == "row" {
				rowNumber, cells, problem := parseTableCompareXLSXRow(decoder, value, lastRow+1, shared)
				depth--
				if problem.Kind != tableCompareProblemNone {
					return nil, 0, problem
				}
				if seenRows[rowNumber] {
					return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
				}
				seenRows[rowNumber] = true
				rowCount++
				if rowNumber > lastRow {
					lastRow = rowNumber
				}
				if rowNumber > tableCompareMaxRows || len(rows) >= tableCompareMaxRows && rowNumber > len(rows) {
					return nil, 0, tableCompareProblemAt(tableCompareTooManyRows)
				}
				for len(rows) < rowNumber {
					rows = append(rows, nil)
				}
				rows[rowNumber-1] = cells
				if len(cells) > maxColumns {
					maxColumns = len(cells)
				}
				if maxColumns > tableCompareMaxColumns {
					return nil, 0, tableCompareProblemAt(tableCompareTooManyColumns)
				}
				if int64(len(rows))*int64(maxColumns) > tableCompareMaxCells {
					return nil, 0, tableCompareProblemAt(tableCompareTooManyCells)
				}
			}
		case xml.EndElement:
			if sheetDataDepth > 0 && depth == sheetDataDepth {
				sheetDataDepth = 0
			}
			depth--
			if depth < 0 {
				return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
			}
		}
	}
	if !rootSeen || depth != 0 {
		return nil, 0, tableCompareProblemAt(tableCompareXLSXInvalid)
	}
	return rows, maxColumns, tableCompareProblem{}
}

func writeTableCompareXLSX(ctx context.Context, out io.Writer, rows [][]string) error {
	if len(rows) > tableCompareMaxRows {
		return errTableCompareEntryTooLarge
	}
	maxColumns := 0
	for _, row := range rows {
		if len(row) > maxColumns {
			maxColumns = len(row)
		}
	}
	if maxColumns > tableCompareMaxColumns || int64(len(rows))*int64(maxColumns) > tableCompareMaxCells {
		return errTableCompareEntryTooLarge
	}
	writer := zip.NewWriter(out)
	writeText := func(name, text string) error {
		entry, err := writer.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(entry, text)
		return err
	}
	contentTypes := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
		`</Types>`
	rootRelationships := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
		`</Relationships>`
	workbook := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<sheets><sheet name="Merged" sheetId="1" r:id="rId1"/></sheets>` +
		`</workbook>`
	workbookRelationships := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
		`</Relationships>`
	metadataBytes := int64(len(contentTypes) + len(rootRelationships) + len(workbook) + len(workbookRelationships))
	if metadataBytes >= tableCompareExpandedLimitBytes {
		return errTableCompareEntryTooLarge
	}
	if err := writeText("[Content_Types].xml", contentTypes); err != nil {
		return err
	}
	if err := writeText("_rels/.rels", rootRelationships); err != nil {
		return err
	}
	if err := writeText("xl/workbook.xml", workbook); err != nil {
		return err
	}
	if err := writeText("xl/_rels/workbook.xml.rels", workbookRelationships); err != nil {
		return err
	}
	sheet, err := writer.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	buffered := bufio.NewWriterSize(&tableCompareLimitedWriter{
		w:         sheet,
		remaining: tableCompareExpandedLimitBytes - metadataBytes,
	}, 64<<10)
	if _, err := io.WriteString(buffered, `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`); err != nil {
		return err
	}
	for rowIndex, row := range rows {
		if rowIndex&255 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if len(row) > tableCompareMaxColumns {
			return errTableCompareEntryTooLarge
		}
		if _, err := io.WriteString(buffered, `<row r="`+strconv.Itoa(rowIndex+1)+`">`); err != nil {
			return err
		}
		for column, cell := range row {
			if cell == "" && column != maxColumns-1 {
				continue
			}
			if len(cell) > tableCompareMaxCellBytes || !tableCompareTextIsValid(cell) {
				return errTableCompareEntryTooLarge
			}
			reference := tableCompareColumnLetters(column+1) + strconv.Itoa(rowIndex+1)
			if _, err := io.WriteString(buffered, `<c r="`+reference+`" t="inlineStr"><is><t`); err != nil {
				return err
			}
			if strings.TrimSpace(cell) != cell {
				if _, err := io.WriteString(buffered, ` xml:space="preserve"`); err != nil {
					return err
				}
			}
			if _, err := io.WriteString(buffered, `>`); err != nil {
				return err
			}
			if err := xml.EscapeText(buffered, []byte(cell)); err != nil {
				return err
			}
			if _, err := io.WriteString(buffered, `</t></is></c>`); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(buffered, `</row>`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(buffered, `</sheetData></worksheet>`); err != nil {
		return err
	}
	if err := buffered.Flush(); err != nil {
		return err
	}
	return writer.Close()
}
