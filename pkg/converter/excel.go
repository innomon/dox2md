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

	var buf strings.Builder

	// Determine max number of columns
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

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
			buf.WriteString(" | ")
		}
		buf.WriteString("\n")

		// Header Separator (after first row)
		if i == 0 {
			buf.WriteString("| ")
			for colIdx := 0; colIdx < maxCols; colIdx++ {
				buf.WriteString("--- | ")
			}
			buf.WriteString("\n")
		}
	}

	return buf.String()
}
