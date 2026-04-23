package converter

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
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

	if _, err := io.Copy(tempFile, r); err != nil {
		return "", fmt.Errorf("failed to copy to temp file: %w", err)
	}

	// pdfcpu extract text
	// Note: pdfcpu's text extraction is somewhat limited in terms of structure,
	// but it's the best CGO-free option.
	var extractedText []string
	
	// We use api.ExtractText to get text content.
	// It returns a list of strings, one for each page or object depending on options.
	// However, api.ExtractText usually writes to files.
	// Let's look for a way to get it in memory or use a workaround.
	
	// Actually, pdfcpu api for text extraction might be tricky for direct string return.
	// We'll use a simplified approach if direct extraction is hard, 
	// but let's try to use the model and api properly.
	
	// For now, we'll use a placeholder or a simpler extraction if possible.
	// pdfcpu.ExtractText(rs io.ReadSeeker, outDir string, fileNames []string, conf *model.Configuration)
	
	// Let's try to use the api.ExtractText with a temp dir.
	tempDir, err := os.MkdirTemp("", "dox2md-pdf-ext-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	if err := api.ExtractTextFile(tempFile.Name(), tempDir, nil, nil); err != nil {
		return "", fmt.Errorf("failed to extract text: %w", err)
	}

	files, err := os.ReadDir(tempDir)
	if err != nil {
		return "", fmt.Errorf("failed to read extracted files: %w", err)
	}

	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".txt") {
			content, err := os.ReadFile(tempDir + "/" + f.Name())
			if err == nil {
				extractedText = append(extractedText, string(content))
			}
		}
	}

	return strings.Join(extractedText, "\n\n"), nil
}
