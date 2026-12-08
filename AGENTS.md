# Copilot Instructions

## What This Is

`sheetgen` is a Go library and CLI tool that converts HTML to XLSX. Developers define Excel workbooks using HTML tables (with `<colgroup>`, `rowspan`/`colspan`, `<b>`/`<i>`, `<a href>`, and `data-worksheet`) and `sheetgen` produces an `.xlsx` file. An optional template `.xlsx` can be provided to inherit styles.

## Commands

```bash
go build -o sheetgen ./cmd/sheetgen/   # Build the CLI binary
go test ./...                           # Run all tests
go test -run TestParseHTML_SimpleTable -v  # Run a single test
go fmt ./...                            # Format code
go vet ./...                            # Vet code
```

## Architecture

```
sheetgen.go       # Public API: Generate(), GenerateFromReader(), GenerateOptions
parser.go         # HTML → []Worksheet (Worksheet, Row, Cell, CellStyle, Column types)
generator.go      # []Worksheet → .xlsx via excelize; Generator struct
cmd/sheetgen/     # Cobra CLI wrapping the public API
```

**Data flow:** HTML bytes → `parseHTML()` → `[]Worksheet` → `Generator.GenerateExcel()` → `.xlsx`

`sheetgen.go` is the only public surface. `parser.go` and `generator.go` export nothing — they are internal to the package.

## Key Conventions

**Error handling:** Use `github.com/cockroachdb/errors` (`.Wrap()`, `.Wrapf()`), not `fmt.Errorf`. Errors include stack traces automatically.

**Logging:** Use `github.com/rs/zerolog/log`, not the standard `log` package.

**Cell merge math:** `rowspan`/`colspan` values are inclusive. A `rowspan=2` spans rows `[row, row+1]`. Excel merge call: `(row, col)` to `(row + rowspan - 1, col + colspan - 1)`. The column index advances by `cell.Colspan` each iteration.

**Excel styles:** Bold, italic, and bold+italic styles are created once at generation time and reused by ID. Add new styles in `generator.go` following that same pattern.

**Hyperlink type detection (`parseHyperlinkURL` in `generator.go`):** URLs with a scheme (`http://`, `https://`, `ftp://`, `mailto:`) → external. Format `SheetName#CellRef` → internal (Excel cross-sheet link). Default is external.

**Worksheet naming:** Set via `data-worksheet` attribute on `<table>`. Falls back to `"Sheet1"`. The first sheet renames the default; additional sheets are appended.

## Test Structure

- `parser_test.go` — unit tests for `parseHTML()`, inline HTML strings as input
- `generator_test.go` — table-driven unit tests for `parseHyperlinkURL()`
- `integration_test.go` — end-to-end tests: write temp HTML → `Generate()` → open `.xlsx` with excelize → assert cell values/styles
- `test/testdata/` — reference HTML files (`example.html`, `financial-report.html`), not auto-run

Refer to AGENTS.md at the repository root for all project instructions, standards, and workflow guidelines.
