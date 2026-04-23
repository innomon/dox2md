# Implementation Plan: dox2md

## Phase 1: The Engine (Pure Go)
- [x] Initialize Go module and set `CGO_ENABLED=0`.
- [x] Create `Converter` interface with `Convert(io.Reader) (string, error)`.
- [x] Implement `ExcelConverter` using `excelize`.
- [x] Implement `WordConverter` using `godocx`.
- [x] Implement `PDFConverter` using `ledongthuc/pdf`.
- [x] Implement `PowerPointConverter` using `archive/zip`.
- [x] Implement `HTMLConverter` using `goquery`.

## Phase 2: Custom CLI
- [x] Build the manual command dispatcher in `main.go`.
- [x] Implement `flag.FlagSet` for per-command argument parsing.
- [ ] Create `ingest` logic using `filepath.WalkDir` with a worker pool.

## Phase 3: MCP & ADK
- [ ] Implement the MCP server using `github.com/modelcontextprotocol/go-sdk`.
- [ ] Implement the ADK tool registration.
- [ ] Add a `doctor` command for dependency verification.

## Phase 4: Optimization
- [ ] Refine Markdown table formatting.
- [ ] Add "Text Only" fallback.
- [ ] Configure cross-compilation builds.
