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
