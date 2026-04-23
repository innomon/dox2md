package converter

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ExcelConverter implements the Converter interface for Excel files.
type ExcelConverter struct{}

// NewExcelConverter creates a new ExcelConverter.
func NewExcelConverter() *ExcelConverter {
	return &ExcelConverter{}
}

// Convert reads an Excel file from the reader and returns it as Markdown.
func (c *ExcelConverter) Convert(r io.Reader) (string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return "", fmt.Errorf("failed to open excel reader: %w", err)
	}
	defer f.Close()

	var buf strings.Builder
	sheets := f.GetSheetList()

	for i, sheetName := range sheets {
		if i > 0 {
			buf.WriteString("\n\n")
		}
		buf.WriteString(fmt.Sprintf("## Sheet: %s\n\n", sheetName))

		rows, err := f.GetRows(sheetName)
		if err != nil {
			buf.WriteString(fmt.Sprintf("Error reading sheet %s: %v\n", sheetName, err))
			continue
		}

		if len(rows) == 0 {
			buf.WriteString("*Empty sheet*\n")
			continue
		}

		markdownTable := formatAsMarkdownTable(rows)
		buf.WriteString(markdownTable)
	}

	return buf.String(), nil
}

// formatAsMarkdownTable converts 2D slice of strings to a Markdown table.
func formatAsMarkdownTable(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}

	// Clean up rows: remove trailing empty rows
	lastNonEmptyRow := -1
	for i := len(rows) - 1; i >= 0; i-- {
		rowEmpty := true
		for _, cell := range rows[i] {
			if strings.TrimSpace(cell) != "" {
				rowEmpty = false
				break
			}
		}
		if !rowEmpty {
			lastNonEmptyRow = i
			break
		}
	}

	if lastNonEmptyRow == -1 {
		return ""
	}
	rows = rows[:lastNonEmptyRow+1]

	// Determine max number of columns and column widths
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	// Clean up columns: remove trailing empty columns
	lastNonEmptyCol := -1
	for colIdx := maxCols - 1; colIdx >= 0; colIdx-- {
		colEmpty := true
		for _, row := range rows {
			if colIdx < len(row) && strings.TrimSpace(row[colIdx]) != "" {
				colEmpty = false
				break
			}
		}
		if !colEmpty {
			lastNonEmptyCol = colIdx
			break
		}
	}
	if lastNonEmptyCol == -1 {
		return ""
	}
	maxCols = lastNonEmptyCol + 1

	colWidths := make([]int, maxCols)
	for _, row := range rows {
		for colIdx := 0; colIdx < maxCols; colIdx++ {
			if colIdx < len(row) {
				l := len(strings.TrimSpace(row[colIdx]))
				if l > colWidths[colIdx] {
					colWidths[colIdx] = l
				}
			}
		}
	}
	// Ensure minimum width for header separator
	for i := range colWidths {
		if colWidths[i] < 3 {
			colWidths[i] = 3
		}
	}

	var buf strings.Builder

	// Helper to escape pipe characters in Markdown table cells
	escapeCell := func(s string) string {
		s = strings.ReplaceAll(s, "|", "\\|")
		s = strings.ReplaceAll(s, "\n", "<br>")
		return strings.TrimSpace(s)
	}

	for i, row := range rows {
		// Table Row
		buf.WriteString("| ")
		for colIdx := 0; colIdx < maxCols; colIdx++ {
			val := ""
			if colIdx < len(row) {
				val = escapeCell(row[colIdx])
			}
			buf.WriteString(val)
			// Padding
			padding := colWidths[colIdx] - len(val)
			if padding > 0 {
				buf.WriteString(strings.Repeat(" ", padding))
			}
			buf.WriteString(" | ")
		}
		buf.WriteString("\n")

		// Header Separator (after first row)
		if i == 0 {
			buf.WriteString("| ")
			for colIdx := 0; colIdx < maxCols; colIdx++ {
				buf.WriteString(strings.Repeat("-", colWidths[colIdx]))
				buf.WriteString(" | ")
			}
			buf.WriteString("\n")
		}
	}

	return buf.String()
}
