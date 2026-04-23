package main

import (
	"flag"
	"fmt"
	"os"

	"dox2md/pkg/converter"
)

var reg *converter.Registry

func init() {
	reg = converter.NewRegistry()
	reg.Register(".xlsx", converter.NewExcelConverter())
	reg.Register(".xlsm", converter.NewExcelConverter())
	reg.Register(".docx", converter.NewWordConverter())
	reg.Register(".pdf", converter.NewPDFConverter())
	reg.Register(".pptx", converter.NewPowerPointConverter())
	reg.Register(".html", converter.NewHTMLConverter())
	reg.Register(".htm", converter.NewHTMLConverter())

	registerCommand(Command{
		Name:        "convert",
		Description: "Converts a single file to Markdown.",
		Execute:     executeConvert,
	})

	registerCommand(Command{
		Name:        "ingest",
		Description: "Recursively converts all supported files in a directory.",
		Execute:     executeIngest,
	})

	registerCommand(Command{
		Name:        "mcp",
		Description: "Starts the MCP server.",
		Execute:     executeMCP,
	})
}

func executeConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	fs.Parse(args)

	if fs.NArg() < 1 {
		return fmt.Errorf("missing file path")
	}

	path := fs.Arg(0)
	conv, err := reg.Get(path)
	if err != nil {
		return err
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	markdown, err := conv.Convert(f)
	if err != nil {
		return fmt.Errorf("conversion failed: %w", err)
	}

	fmt.Print(markdown)
	return nil
}

func executeIngest(args []string) error {
	fmt.Println("Ingest command not yet fully implemented.")
	return nil
}

func executeMCP(args []string) error {
	fmt.Println("MCP server not yet implemented.")
	return nil
}
