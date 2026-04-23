package converter

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
)

// WordConverter implements the Converter interface for DOCX files.
type WordConverter struct{}

// NewWordConverter creates a new WordConverter.
func NewWordConverter() *WordConverter {
	return &WordConverter{}
}

// Convert converts a DOCX file to Markdown.
func (c *WordConverter) Convert(r io.Reader) (string, error) {
	tempFile, err := os.CreateTemp("", "dox2md-word-*.docx")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := io.Copy(tempFile, r); err != nil {
		return "", fmt.Errorf("failed to copy to temp file: %w", err)
	}

	doc, err := godocx.OpenDocument(tempFile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to open docx: %w", err)
	}

	var buf bytes.Buffer
	if doc.Document != nil && doc.Document.Body != nil {
		for _, child := range doc.Document.Body.Children {
			if child.Para != nil {
				text := extractParaText(child.Para)
				if text != "" {
					buf.WriteString(text)
					buf.WriteString("\n\n")
				}
			}
		}
	}

	return buf.String(), nil
}

func extractParaText(p *docx.Paragraph) string {
	var sb strings.Builder
	// Accessing underlying ct (Complex Type)
	ct := p.GetCT()
	for _, child := range ct.Children {
		if child.Run != nil {
			for _, runChild := range child.Run.Children {
				if runChild.Text != nil {
					sb.WriteString(runChild.Text.Text)
				}
			}
		}
	}
	return sb.String()
}
