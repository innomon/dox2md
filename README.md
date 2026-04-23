# dox2md

High-performance, pure Go (cgo-free) port of Microsoft’s MarkItDown toolkit.

## Overview
dox2md provides a unified interface to convert various file formats (PDF, DOCX, XLSX, PPTX) into clean Markdown optimized for LLM context ingestion.

## Key Features
- **Pure Go**: Strictly CGO-free for easy cross-compilation.
- **CLI**: Zero-dependency custom command registry.
- **MCP Support**: Model Context Protocol server implementation.
- **ADK Integration**: Gemini-ready tool registration via ADK Go-SDK.

## Supported Formats
- PDF (via pdfcpu)
- Excel (via excelize)
- Word (via godocx)
- PPTX (via Go-pptx)
- HTML (via goquery)
