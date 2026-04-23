package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"dox2md/pkg/converter"
	"dox2md/pkg/mcp"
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
	reg.Register(".txt", converter.NewTextConverter())
	reg.Register(".adoc", converter.NewAsciiDocConverter())
	reg.Register(".asciidoc", converter.NewAsciiDocConverter())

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

	registerCommand(Command{
		Name:        "doctor",
		Description: "Verifies registered converters and environment.",
		Execute:     executeDoctor,
	})

	registerCommand(Command{
		Name:        "help",
		Description: "Prints this help message.",
		Execute:     executeHelp,
	})
}

func executeHelp(args []string) error {
	fmt.Fprintf(os.Stderr, "Usage: dox2md <command> [arguments]\n\n")
	fmt.Fprintf(os.Stderr, "Commands:\n")
	
	// Sort command names for consistent output
	var names []string
	for name := range Commands {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		cmd := Commands[name]
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", cmd.Name, cmd.Description)
	}
	fmt.Fprintf(os.Stderr, "\nUse \"dox2md <command> -h\" for more information about a command.\n")
	return nil
}

func executeDoctor(args []string) error {
	fmt.Println("dox2md Doctor - Environment Verification")
	fmt.Println("----------------------------------------")
	fmt.Printf("CGO_ENABLED: %s\n", os.Getenv("CGO_ENABLED"))

	extensions := []string{".xlsx", ".docx", ".pdf", ".pptx", ".html"}
	for _, ext := range extensions {
		_, err := reg.Get("test" + ext)
		status := "OK"
		if err != nil {
			status = "MISSING: " + err.Error()
		}
		fmt.Printf("Converter for %-6s: %s\n", ext, status)
	}

	return nil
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
		// Fallback to text converter
		conv = converter.NewTextConverter()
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
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	outputDir := fs.String("output", "output_md", "Directory to save converted Markdown files.")
	concurrency := fs.Int("concurrency", 4, "Number of concurrent workers.")
	fs.Parse(args)

	if fs.NArg() < 1 {
		return fmt.Errorf("missing input directory")
	}
	inputDir := fs.Arg(0)

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	type task struct {
		path string
		rel  string
	}

	tasks := make(chan task)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range tasks {
				func() {
					conv, err := reg.Get(t.path)
					if err != nil {
						conv = converter.NewTextConverter()
					}

					f, err := os.Open(t.path)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error opening %s: %v\n", t.path, err)
						return
					}
					defer f.Close()

					markdown, err := conv.Convert(f)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Conversion failed for %s: %v\n", t.path, err)
						return
					}

					outPath := filepath.Join(*outputDir, t.rel+".md")
					if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
						fmt.Fprintf(os.Stderr, "Error creating directory for %s: %v\n", outPath, err)
						return
					}

					if err := os.WriteFile(outPath, []byte(markdown), 0644); err != nil {
						fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", outPath, err)
						return
					}

					fmt.Printf("Converted: %s -> %s\n", t.path, outPath)
				}()
			}
		}()
	}

	// Walk directory and send tasks
	err := filepath.WalkDir(inputDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, err := filepath.Rel(inputDir, path)
			if err != nil {
				return err
			}
			tasks <- task{path: path, rel: rel}
		}
		return nil
	})

	close(tasks)
	wg.Wait()

	return err
}

func executeMCP(args []string) error {
	fmt.Println("Starting MCP server on stdio...")
	server := mcp.NewServer(reg)
	return server.Run(context.Background())
}
