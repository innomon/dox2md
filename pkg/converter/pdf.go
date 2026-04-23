package converter

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/ledongthuc/pdf"
)

// PDFConverter implements the Converter interface for PDF files.
type PDFConverter struct{}

// NewPDFConverter creates a new PDFConverter.
func NewPDFConverter() *PDFConverter {
	return &PDFConverter{}
}

// Convert converts a PDF file to Markdown.
func (c *PDFConverter) Convert(r io.Reader) (string, error) {
	tempFile, err := os.CreateTemp("", "dox2md-pdf-*.pdf")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	size, err := io.Copy(tempFile, r)
	if err != nil {
		return "", fmt.Errorf("failed to copy to temp file: %w", err)
	}

	f, pdfReader, err := pdf.Open(tempFile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to open pdf: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	b, err := pdfReader.GetPlainText()
	if err != nil {
		// Fallback: iterate pages
		numPages := pdfReader.NumPage()
		for i := 1; i <= numPages; i++ {
			p := pdfReader.Page(i)
			if p.V.IsNull() {
				continue
			}
			text, err := p.GetPlainText(nil)
			if err == nil {
				buf.WriteString(text)
				buf.WriteString("\n\n")
			}
		}
	} else {
		buf.ReadFrom(b)
	}

	if buf.Len() == 0 && size > 0 {
		return "", fmt.Errorf("no text extracted from PDF")
	}

	return buf.String(), nil
}
