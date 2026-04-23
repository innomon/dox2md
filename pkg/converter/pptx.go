package converter

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/Muprprpr/Go-pptx"
)

// PowerPointConverter implements the Converter interface for PPTX files.
type PowerPointConverter struct{}

// NewPowerPointConverter creates a new PowerPointConverter.
func NewPowerPointConverter() *PowerPointConverter {
	return &PowerPointConverter{}
}

// Convert converts a PPTX file to Markdown.
func (c *PowerPointConverter) Convert(r io.Reader) (string, error) {
	tempFile, err := os.CreateTemp("", "dox2md-pptx-*.pptx")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := io.Copy(tempFile, r); err != nil {
		return "", fmt.Errorf("failed to copy to temp file: %w", err)
	}

	presentation, err := pptx.Open(tempFile.Name())
	if err != nil {
		return "", fmt.Errorf("failed to open pptx: %w", err)
	}

	var buf bytes.Buffer
	for i, slide := range presentation.Slides() {
		buf.WriteString(fmt.Sprintf("## Slide %d\n\n", i+1))
		for _, text := range slide.Text() {
			buf.WriteString(text)
			buf.WriteString("\n\n")
		}
	}

	return buf.String(), nil
}
