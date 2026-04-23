package converter

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/gomutex/godocx"
)

// WordConverter implements the Converter interface for DOCX files.
type WordConverter struct{}

// NewWordConverter creates a new WordConverter.
func NewWordConverter() *WordConverter {
	return &WordConverter{}
}

// Convert converts a DOCX file to Markdown.
func (c *WordConverter) Convert(r io.Reader) (string, error) {
	// godocx often requires a file path or a seekable reader.
	// We'll write to a temp file to be safe and compatible with most DOCX libraries.
	tempFile, err := os.CreateTemp("", "dox2md-word-*.docx")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := io.Copy(tempFile, r); err != nil {
		return "", fmt.Errorf("failed to copy to temp file: %w", err)
	}

	doc, err := godocx.Open(tempFile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to open docx: %w", err)
	}

	var buf bytes.Buffer
	for _, p := range doc.Paragraphs() {
		buf.WriteString(p.Text())
		buf.WriteString("\n\n")
	}

	return buf.String(), nil
}
