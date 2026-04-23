package adk

import (
	"fmt"
	"os"

	"dox2md/pkg/converter"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

// ConvertArgs defines the input for the dox2md tool.
type ConvertArgs struct {
	Path string `json:"path" jsonschema:"description=The absolute path to the file to convert to Markdown"`
}

// ConvertResult defines the output of the dox2md tool.
type ConvertResult struct {
	Markdown string `json:"markdown" jsonschema:"description=The converted Markdown content"`
}

// NewConvertTool creates an ADK tool for dox2md conversion.
func NewConvertTool(reg *converter.Registry) (tool.Tool, error) {
	return functiontool.New(functiontool.Config{
		Name:        "dox2md_convert",
		Description: "Converts documents (PDF, DOCX, XLSX, PPTX, HTML) to clean Markdown for LLMs.",
		Function: func(ctx tool.Context, args ConvertArgs) (ConvertResult, error) {
			conv, err := reg.Get(args.Path)
			if err != nil {
				return ConvertResult{}, err
			}

			f, err := os.Open(args.Path)
			if err != nil {
				return ConvertResult{}, fmt.Errorf("failed to open file: %w", err)
			}
			defer f.Close()

			markdown, err := conv.Convert(f)
			if err != nil {
				return ConvertResult{}, fmt.Errorf("conversion failed: %w", err)
			}

			return ConvertResult{Markdown: markdown}, nil
		},
	})
}
