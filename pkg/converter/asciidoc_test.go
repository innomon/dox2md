package converter

import (
	"strings"
	"testing"
)

func TestAsciiDocConverter_Convert(t *testing.T) {
	input := `= Document Title
== Section 1
This is a *bold* word and an _italic_ one.
Also ` + "`monospace`" + `.

* Item 1
* Item 2

. Ordered 1
. Ordered 2

----
code block
----

link:http://example.com[Example Site]
image::http://example.com/img.png[Alt Text]
`
	expected := `# Document Title
## Section 1
This is a **bold** word and an *italic* one.
Also ` + "`monospace`" + `.

- Item 1
- Item 2

1. Ordered 1
1. Ordered 2

` + "```" + `
code block
` + "```" + `

[Example Site](http://example.com)
![Alt Text](http://example.com/img.png)
`

	c := NewAsciiDocConverter()
	output, err := c.Convert(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	// Compare line by line to ignore trailing whitespace/newline differences if any
	linesOut := strings.Split(strings.TrimSpace(output), "\n")
	linesExp := strings.Split(strings.TrimSpace(expected), "\n")

	if len(linesOut) != len(linesExp) {
		t.Fatalf("Expected %d lines, got %d\nOutput:\n%s", len(linesExp), len(linesOut), output)
	}

	for i := range linesOut {
		if strings.TrimSpace(linesOut[i]) != strings.TrimSpace(linesExp[i]) {
			t.Errorf("Line %d mismatch:\nGot:  %q\nWant: %q", i+1, linesOut[i], linesExp[i])
		}
	}
}
