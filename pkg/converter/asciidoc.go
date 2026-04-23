package converter

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// AsciiDocConverter implements the Converter interface for AsciiDoc files.
type AsciiDocConverter struct{}

// NewAsciiDocConverter creates a new AsciiDocConverter.
func NewAsciiDocConverter() *AsciiDocConverter {
	return &AsciiDocConverter{}
}

// Convert transforms AsciiDoc content to Markdown using regex-based rules.
func (c *AsciiDocConverter) Convert(r io.Reader) (string, error) {
	var sb strings.Builder
	scanner := bufio.NewScanner(r)

	inCodeBlock := false
	
	// Regex patterns for inline formatting
	reBold := regexp.MustCompile(`\*([^\s*][^*]*[^\s*])\*`)
	reItalic := regexp.MustCompile(`_([^\s_][^_]*[^\s_])_`)
	reMono := regexp.MustCompile("`([^`]+)`")
	reLink := regexp.MustCompile(`(?:link:)?(https?://[^\s\[]+)\[([^\]]*)\]`)
	reImage := regexp.MustCompile(`image:+(https?://[^\s\[]+)\[([^\]]*)\]`)

	for scanner.Scan() {
		line := scanner.Text()

		// Code Blocks (----)
		if strings.HasPrefix(line, "----") {
			if inCodeBlock {
				sb.WriteString("```\n")
				inCodeBlock = false
			} else {
				sb.WriteString("```\n")
				inCodeBlock = true
			}
			continue
		}

		if inCodeBlock {
			sb.WriteString(line + "\n")
			continue
		}

		// Headers (=, ==, ===, etc.)
		if strings.HasPrefix(line, "=") {
			headerLevel := 0
			for i := 0; i < len(line) && line[i] == '='; i++ {
				headerLevel++
			}
			if headerLevel > 0 && headerLevel < len(line) && (line[headerLevel] == ' ' || line[headerLevel] == '\t') {
				sb.WriteString(strings.Repeat("#", headerLevel) + line[headerLevel:] + "\n")
				continue
			}
		}

		// Unordered Lists (*, **, etc.)
		if strings.HasPrefix(strings.TrimSpace(line), "* ") {
			// AsciiDoc uses * for level 1, ** for level 2
			// We'll simplify to just - for Markdown
			sb.WriteString("- " + strings.TrimSpace(line[2:]) + "\n")
			continue
		}

		// Ordered Lists (. )
		if strings.HasPrefix(strings.TrimSpace(line), ". ") {
			sb.WriteString("1. " + strings.TrimSpace(line[2:]) + "\n")
			continue
		}

		// Inline transformations
		line = reBold.ReplaceAllString(line, "**$1**")
		line = reItalic.ReplaceAllString(line, "*$1*")
		line = reMono.ReplaceAllString(line, "`$1`")
		line = reImage.ReplaceAllString(line, "![$2]($1)")
		line = reLink.ReplaceAllString(line, "[$2]($1)")
		
		// If link text is empty, use URL
		line = strings.ReplaceAll(line, "[](", "[$1](")

		sb.WriteString(line + "\n")
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return sb.String(), nil
}
