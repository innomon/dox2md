package converter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExcelConverter_Convert(t *testing.T) {
	// Create a new Excel file in memory
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.SetCellValue(sheetName, "A1", "Header1")
	f.SetCellValue(sheetName, "B1", "Header2")
	f.SetCellValue(sheetName, "A2", "Data1")
	f.SetCellValue(sheetName, "B2", "Data2")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("failed to write excel to buffer: %v", err)
	}

	converter := NewExcelConverter()
	markdown, err := converter.Convert(&buf)
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	// Verify the output contains expected strings
	if !strings.Contains(markdown, "## Sheet: Sheet1") {
		t.Errorf("Expected sheet header not found")
	}
	if !strings.Contains(markdown, "| Header1 | Header2 |") {
		t.Errorf("Expected table header row not found")
	}
	if !strings.Contains(markdown, "| --- | --- |") {
		t.Errorf("Expected table separator not found")
	}
	if !strings.Contains(markdown, "| Data1 | Data2 |") {
		t.Errorf("Expected data row not found")
	}
}
