# sheetgen

`sheetgen` is a declarative Excel generation tool that converts HTML to XLSX format. It allows you to use HTML tables with custom attributes to define worksheets, cell merging, column widths, and styling.

## Overview

sheetgen enables you to generate Excel workbooks using HTML as a declarative markup language. This approach offers several benefits:

- **Better Visualization**: See the structure of your Excel output directly in HTML
- **Easy Modification**: Use familiar HTML syntax instead of imperative Excel API calls
- **Template Integration**: Generate HTML with Jinja2 (Python) or Templ (Go) before converting to Excel
- **Version Control Friendly**: HTML source is more readable in diffs than imperative code

## Installation

### From Source

```bash
go install github.com/brightpuddle/sheetgen/cmd/sheetgen@latest
```

### Build Locally

```bash
git clone https://github.com/brightpuddle/sheetgen.git
cd sheetgen
go build -o sheetgen ./cmd/sheetgen/
```

## Usage

### CLI

Generate an Excel workbook from HTML:

```bash
sheetgen generate input.html output.xlsx
```

With an optional template file to adopt existing styles:

```bash
sheetgen generate input.html output.xlsx --template template.xlsx
```

### As a Go Library

```go
package main

import (
    "github.com/brightpuddle/sheetgen"
)

func main() {
    opts := sheetgen.GenerateOptions{
        InputHTML:    "input.html",
        OutputXLSX:   "output.xlsx",
        TemplateXLSX: "", // Optional
    }
    
    if err := sheetgen.Generate(opts); err != nil {
        panic(err)
    }
}
```

## HTML Syntax

### Basic Table

Each HTML `<table>` element represents a worksheet:

```html
<table data-worksheet="Sales Data">
    <tr>
        <td>Product</td>
        <td>Revenue</td>
    </tr>
    <tr>
        <td>Widget A</td>
        <td>$1,000</td>
    </tr>
</table>
```

### Multiple Worksheets

Multiple tables create multiple worksheets:

```html
<table data-worksheet="Q1 Sales">
    <tr><td>Q1 Data</td></tr>
</table>

<table data-worksheet="Q2 Sales">
    <tr><td>Q2 Data</td></tr>
</table>
```

### Cell Merging

Use standard HTML `rowspan` and `colspan` attributes:

```html
<table>
    <tr>
        <td colspan="2">Merged Horizontally</td>
    </tr>
    <tr>
        <td rowspan="2">Merged Vertically</td>
        <td>Cell 1</td>
    </tr>
    <tr>
        <td>Cell 2</td>
    </tr>
</table>
```

### Column Width

Use `<colgroup>` and `<col>` elements with `width` attributes:

```html
<table>
    <colgroup>
        <col width="20">
        <col width="30">
        <col width="15">
    </colgroup>
    <tr>
        <td>Narrow</td>
        <td>Wide</td>
        <td>Medium</td>
    </tr>
</table>
```

### Text Styling

Use standard HTML styling tags:

```html
<table>
    <tr>
        <td><b>Bold text</b></td>
        <td><i>Italic text</i></td>
        <td><b><i>Bold and italic</i></b></td>
    </tr>
</table>
```

## Supported Features

### MVP Features (Implemented)

- ✅ Multiple worksheets via `data-worksheet` attribute
- ✅ Cell merging via `rowspan` and `colspan`
- ✅ Column width via `<colgroup>` and `<col width="...">`
- ✅ Basic text styling: bold (`<b>`, `<strong>`) and italic (`<i>`, `<em>`)
- ✅ Optional template file support for adopting existing styles
- ✅ CLI tool and Go library interfaces

### Future Enhancements

The following features may be added in future versions:

- Cell background colors
- Font sizes and families
- Cell borders
- Number formatting
- Formulas
- Images
- Charts
- Data validation
- Conditional formatting

## Architecture

sheetgen follows a clean, modular architecture:

```
sheetgen/
├── cmd/sheetgen/       # CLI entry point
├── *.go                # Public API and core library
│   ├── sheetgen.go     # Main API
│   ├── parser.go       # HTML parsing logic
│   ├── generator.go    # Excel generation logic
│   └── *_test.go       # Unit tests
└── test/testdata/      # Test files and examples
```

### Key Components

- **Parser**: Uses `golang.org/x/net/html` to parse HTML and extract table structures
- **Generator**: Uses `github.com/xuri/excelize/v2` to create Excel workbooks
- **Error Handling**: Uses `github.com/cockroachdb/errors` for enhanced error messages with stack traces
- **Logging**: Uses `github.com/rs/zerolog` for structured logging

## Development

### Running Tests

```bash
go test ./...
```

### Running with Verbose Logging

```bash
# The tool outputs structured logs to stderr
sheetgen generate input.html output.xlsx 2>&1 | tee log.txt
```

### Building

```bash
go build -o sheetgen ./cmd/sheetgen/
```

## Examples

See `test/testdata/example.html` for a complete example with:
- Multiple worksheets
- Column width specification
- Cell merging (rowspan and colspan)
- Text styling (bold and italic)

## Contributing

Contributions are welcome! Please follow Go best practices and ensure:

1. All tests pass: `go test ./...`
2. Code is formatted: `go fmt ./...`
3. No linting errors: `go vet ./...`
4. Documentation is updated for new features

## License

See LICENSE file for details.
