package converter

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// HTMLConverter implements the Converter interface for HTML files.
type HTMLConverter struct{}

// NewHTMLConverter creates a new HTMLConverter.
func NewHTMLConverter() *HTMLConverter {
	return &HTMLConverter{}
}

// Convert converts an HTML file to Markdown.
func (c *HTMLConverter) Convert(r io.Reader) (string, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return "", fmt.Errorf("failed to parse html: %w", err)
	}

	var buf bytes.Buffer

	// Simple heuristic for HTML to Markdown
	doc.Find("body").Each(func(i int, s *goquery.Selection) {
		s.Children().Each(func(i int, child *goquery.Selection) {
			tag := goquery.NodeName(child)
			switch tag {
			case "h1":
				buf.WriteString("# " + strings.TrimSpace(child.Text()) + "\n\n")
			case "h2":
				buf.WriteString("## " + strings.TrimSpace(child.Text()) + "\n\n")
			case "h3":
				buf.WriteString("### " + strings.TrimSpace(child.Text()) + "\n\n")
			case "p":
				buf.WriteString(strings.TrimSpace(child.Text()) + "\n\n")
			case "ul":
				child.Find("li").Each(func(i int, li *goquery.Selection) {
					buf.WriteString("- " + strings.TrimSpace(li.Text()) + "\n")
				})
				buf.WriteString("\n")
			case "ol":
				child.Find("li").Each(func(i int, li *goquery.Selection) {
					buf.WriteString(fmt.Sprintf("%d. %s\n", i+1, strings.TrimSpace(li.Text())))
				})
				buf.WriteString("\n")
			case "pre", "code":
				buf.WriteString("```\n" + child.Text() + "\n```\n\n")
			case "table":
				buf.WriteString(formatHTMLTable(child) + "\n\n")
			default:
				// Fallback to plain text for unknown tags if they have content
				text := strings.TrimSpace(child.Text())
				if text != "" {
					buf.WriteString(text + "\n\n")
				}
			}
		})
	})

	if buf.Len() == 0 {
		// If no body or body children, just get all text
		return strings.TrimSpace(doc.Text()), nil
	}

	return buf.String(), nil
}

func formatHTMLTable(table *goquery.Selection) string {
	var rows [][]string
	table.Find("tr").Each(func(i int, tr *goquery.Selection) {
		var row []string
		tr.Find("th, td").Each(func(j int, td *goquery.Selection) {
			row = append(row, strings.TrimSpace(td.Text()))
		})
		if len(row) > 0 {
			rows = append(rows, row)
		}
	})

	if len(rows) == 0 {
		return ""
	}

	var buf strings.Builder
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	escapeCell := func(s string) string {
		s = strings.ReplaceAll(s, "|", "\\|")
		s = strings.ReplaceAll(s, "\n", "<br>")
		return strings.TrimSpace(s)
	}

	for i, row := range rows {
		buf.WriteString("| ")
		for colIdx := 0; colIdx < maxCols; colIdx++ {
			val := ""
			if colIdx < len(row) {
				val = escapeCell(row[colIdx])
			}
			buf.WriteString(val + " | ")
		}
		buf.WriteString("\n")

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
