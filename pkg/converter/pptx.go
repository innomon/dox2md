package converter

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// PowerPointConverter implements the Converter interface for PPTX files.
type PowerPointConverter struct{}

// NewPowerPointConverter creates a new PowerPointConverter.
func NewPowerPointConverter() *PowerPointConverter {
	return &PowerPointConverter{}
}

// Convert converts a PPTX file to Markdown.
func (c *PowerPointConverter) Convert(r io.Reader) (string, error) {
	// Read into memory to support zip.NewReader
	data, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("failed to open zip: %w", err)
	}

	// Find all slide files
	var slideFiles []*zip.File
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			slideFiles = append(slideFiles, f)
		}
	}

	// Sort slides by name (slide1, slide2, ...)
	sort.Slice(slideFiles, func(i, j int) bool {
		return fNameNum(slideFiles[i].Name) < fNameNum(slideFiles[j].Name)
	})

	var buf bytes.Buffer
	for i, f := range slideFiles {
		buf.WriteString(fmt.Sprintf("## Slide %d\n\n", i+1))
		text, err := extractTextFromSlide(f)
		if err != nil {
			buf.WriteString(fmt.Sprintf("*Error extracting slide text: %v*\n\n", err))
		} else {
			buf.WriteString(text)
			buf.WriteString("\n\n")
		}
	}

	return buf.String(), nil
}

func fNameNum(name string) int {
	re := regexp.MustCompile(`slide(\d+)\.xml`)
	matches := re.FindStringSubmatch(name)
	if len(matches) > 1 {
		var n int
		fmt.Sscanf(matches[1], "%d", &n)
		return n
	}
	return 0
}

func extractTextFromSlide(f *zip.File) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()

	decoder := xml.NewDecoder(rc)
	var sb strings.Builder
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
			if se.Name.Local == "t" {
				var s string
				if err := decoder.DecodeElement(&s, &se); err == nil {
					sb.WriteString(s)
					sb.WriteString(" ")
				}
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}
