package converter

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// WordConverter implements the Converter interface for DOCX files without external dependencies.
type WordConverter struct{}

// NewWordConverter creates a new WordConverter.
func NewWordConverter() *WordConverter {
	return &WordConverter{}
}

// Convert transforms DOCX content to Markdown by parsing the underlying XML.
func (c *WordConverter) Convert(r io.Reader) (string, error) {
	// DOCX is a ZIP file. We need to read it into memory or a temp file to use zip.NewReader.
	data, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("failed to open docx as zip: %w", err)
	}

	// Main content is in word/document.xml
	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}

	if docFile == nil {
		return "", fmt.Errorf("word/document.xml not found in docx")
	}

	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open word/document.xml: %w", err)
	}
	defer rc.Close()

	return parseDocxXML(rc)
}

// Minimal XML structures for DOCX parsing
type wDocument struct {
	Body wBody `xml:"body"`
}

type wBody struct {
	Content []any `xml:",any"`
}

type wP struct {
	Runs []wR `xml:"r"`
}

type wR struct {
	Text []string `xml:"t"`
}

type wTbl struct {
	Rows []wTr `xml:"tr"`
}

type wTr struct {
	Cells []wTc `xml:"tc"`
}

type wTc struct {
	Content []any `xml:",any"`
}

func parseDocxXML(r io.Reader) (string, error) {
	var buf strings.Builder
	decoder := xml.NewDecoder(r)

	for {
		t, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "p" {
				// Paragraph
				text := extractTextFromElement(decoder, &se)
				if text != "" {
					buf.WriteString(text)
					buf.WriteString("\n\n")
				}
			} else if se.Name.Local == "tbl" {
				// Table - simplified extraction
				buf.WriteString(extractTableFromElement(decoder, &se))
				buf.WriteString("\n")
			}
		}
	}

	return buf.String(), nil
}

func extractTextFromElement(decoder *xml.Decoder, start *xml.StartElement) string {
	var sb strings.Builder
	depth := 1
	for {
		t, err := decoder.Token()
		if err != nil || depth == 0 {
			break
		}

		switch se := t.(type) {
		case xml.StartElement:
			depth++
			if se.Name.Local == "t" {
				var s string
				if err := decoder.DecodeElement(&s, &se); err == nil {
					sb.WriteString(s)
					depth-- // DecodeElement consumes the end tag
				}
			}
		case xml.EndElement:
			depth--
		}
	}
	return sb.String()
}

func extractTableFromElement(decoder *xml.Decoder, start *xml.StartElement) string {
	var tableBody [][]string
	var currentRow []string
	
	depth := 1
	for {
		t, err := decoder.Token()
		if err != nil || depth == 0 {
			break
		}

		switch se := t.(type) {
		case xml.StartElement:
			depth++
			if se.Name.Local == "tr" {
				currentRow = []string{}
			} else if se.Name.Local == "tc" {
				cellText := extractTextFromElement(decoder, &se)
				currentRow = append(currentRow, cellText)
				depth--
			}
		case xml.EndElement:
			depth--
			if se.Name.Local == "tr" {
				tableBody = append(tableBody, currentRow)
			} else if se.Name.Local == "tbl" {
				// Table end handled by depth
			}
		}
	}

	if len(tableBody) == 0 {
		return ""
	}

	// Reuse our table formatting logic
	return formatAsMarkdownTable(tableBody)
}
