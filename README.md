# dox2md

A high-performance, **zero-CGO** Go port of Microsoft’s MarkItDown. Convert various document formats to clean Markdown optimized for LLM context.

## Key Features
- **Pure Go**: 100% CGO-free, enabling seamless cross-compilation.
- **Zero-Dependency Core**: Many converters (DOCX, PPTX, AsciiDoc) are implemented using only the Go standard library.
- **Worker-Pool Ingestion**: High-performance recursive directory conversion with concurrency control.
- **MCP Server**: Built-in Model Context Protocol server for integration with AI tools like Claude Desktop.
- **Gemini ADK**: Ready-to-use tool registration for Google's Agent Development Kit.

## Supported Formats
- **PDF**: Reliable text extraction (via `ledongthuc/pdf`).
- **Excel (.xlsx, .xlsm)**: Full table conversion (via `excelize`).
- **Word (.docx)**: Zero-dependency XML parsing of paragraphs and tables.
- **PowerPoint (.pptx)**: Zero-dependency slide-by-slide text extraction.
- **AsciiDoc (.adoc)**: Zero-dependency regex-based conversion.
- **HTML**: Clean Markdown extraction (via `goquery`).
- **Text (.txt)**: Direct passthrough/fallback.

## Installation

```bash
git clone https://github.com/youruser/dox2md
cd dox2md
go build -o dox2md ./cmd/dox2md
```

Or use the provided build script for cross-compilation:
```bash
./build.sh
```

## Usage

### Convert a Single File
```bash
./dox2md convert document.pdf > output.md
```

### Batch Ingest a Directory
```bash
./dox2md ingest --output=markdown_docs --concurrency=8 ./raw_documents
```

### Start MCP Server
```bash
./dox2md mcp
```

### Verify Installation
```bash
./dox2md doctor
```

### Help
```bash
./dox2md help
```

## License
Apache License 2.0
