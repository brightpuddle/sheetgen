package sheetgen

import (
	"testing"
)

func TestParseHTML_SimpleTable(t *testing.T) {
	html := `
<!DOCTYPE html>
<html>
<body>
	<table data-worksheet="TestSheet">
		<tr>
			<td>Cell 1</td>
			<td>Cell 2</td>
		</tr>
		<tr>
			<td>Cell 3</td>
			<td>Cell 4</td>
		</tr>
	</table>
</body>
</html>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	ws := worksheets[0]
	if ws.Name != "TestSheet" {
		t.Errorf("expected worksheet name 'TestSheet', got '%s'", ws.Name)
	}

	if len(ws.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(ws.Rows))
	}

	if len(ws.Rows[0].Cells) != 2 {
		t.Errorf("expected 2 cells in first row, got %d", len(ws.Rows[0].Cells))
	}

	if ws.Rows[0].Cells[0].Value != "Cell 1" {
		t.Errorf("expected 'Cell 1', got '%s'", ws.Rows[0].Cells[0].Value)
	}
}

func TestParseHTML_WithStyling(t *testing.T) {
	html := `
<table>
	<tr>
		<td><b>Bold</b></td>
		<td><i>Italic</i></td>
		<td><b><i>Both</i></b></td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cells := worksheets[0].Rows[0].Cells

	if !cells[0].Style.Bold {
		t.Error("expected first cell to be bold")
	}
	if cells[0].Style.Italic {
		t.Error("expected first cell not to be italic")
	}

	if cells[1].Style.Bold {
		t.Error("expected second cell not to be bold")
	}
	if !cells[1].Style.Italic {
		t.Error("expected second cell to be italic")
	}

	if !cells[2].Style.Bold || !cells[2].Style.Italic {
		t.Error("expected third cell to be both bold and italic")
	}
}

func TestParseHTML_WithMerging(t *testing.T) {
	html := `
<table>
	<tr>
		<td rowspan="2">Merged Vertically</td>
		<td colspan="2">Merged Horizontally</td>
	</tr>
	<tr>
		<td>Cell 1</td>
		<td>Cell 2</td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	row1 := worksheets[0].Rows[0]
	if row1.Cells[0].Rowspan != 2 {
		t.Errorf("expected rowspan 2, got %d", row1.Cells[0].Rowspan)
	}
	if row1.Cells[1].Colspan != 2 {
		t.Errorf("expected colspan 2, got %d", row1.Cells[1].Colspan)
	}
}

func TestParseHTML_WithColGroup(t *testing.T) {
	html := `
<table>
	<colgroup>
		<col width="100">
		<col width="200">
	</colgroup>
	<tr>
		<td>Cell 1</td>
		<td>Cell 2</td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cols := worksheets[0].Columns
	if len(cols) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(cols))
	}

	if cols[0].Width != 100 {
		t.Errorf("expected width 100, got %f", cols[0].Width)
	}
	if cols[1].Width != 200 {
		t.Errorf("expected width 200, got %f", cols[1].Width)
	}
}

func TestParseHTML_MultipleWorksheets(t *testing.T) {
	html := `
<html>
<body>
	<table data-worksheet="Sheet1">
		<tr><td>Data 1</td></tr>
	</table>
	<table data-worksheet="Sheet2">
		<tr><td>Data 2</td></tr>
	</table>
</body>
</html>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 2 {
		t.Fatalf("expected 2 worksheets, got %d", len(worksheets))
	}

	if worksheets[0].Name != "Sheet1" {
		t.Errorf("expected first worksheet name 'Sheet1', got '%s'", worksheets[0].Name)
	}
	if worksheets[1].Name != "Sheet2" {
		t.Errorf("expected second worksheet name 'Sheet2', got '%s'", worksheets[1].Name)
	}
}

func TestParseHTML_WithExternalHyperlink(t *testing.T) {
	html := `
<table>
	<tr>
		<td><a href="https://github.com">GitHub</a></td>
		<td><a href="http://example.com">Example</a></td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cells := worksheets[0].Rows[0].Cells

	if cells[0].Value != "GitHub" {
		t.Errorf("expected 'GitHub', got '%s'", cells[0].Value)
	}
	if cells[0].HyperlinkURL != "https://github.com" {
		t.Errorf("expected 'https://github.com', got '%s'", cells[0].HyperlinkURL)
	}

	if cells[1].Value != "Example" {
		t.Errorf("expected 'Example', got '%s'", cells[1].Value)
	}
	if cells[1].HyperlinkURL != "http://example.com" {
		t.Errorf("expected 'http://example.com', got '%s'", cells[1].HyperlinkURL)
	}
}

func TestParseHTML_WithInternalHyperlink(t *testing.T) {
	html := `
<table>
	<tr>
		<td><a href="Sheet2#A1">Link to Sheet2</a></td>
		<td><a href="Summary#Z10">Link to Summary</a></td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cells := worksheets[0].Rows[0].Cells

	if cells[0].Value != "Link to Sheet2" {
		t.Errorf("expected 'Link to Sheet2', got '%s'", cells[0].Value)
	}
	if cells[0].HyperlinkURL != "Sheet2#A1" {
		t.Errorf("expected 'Sheet2#A1', got '%s'", cells[0].HyperlinkURL)
	}

	if cells[1].Value != "Link to Summary" {
		t.Errorf("expected 'Link to Summary', got '%s'", cells[1].Value)
	}
	if cells[1].HyperlinkURL != "Summary#Z10" {
		t.Errorf("expected 'Summary#Z10', got '%s'", cells[1].HyperlinkURL)
	}
}

func TestParseHTML_WithStyledHyperlink(t *testing.T) {
	html := `
<table>
	<tr>
		<td><a href="https://github.com"><b>Bold Link</b></a></td>
		<td><a href="http://example.com"><i>Italic Link</i></a></td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cells := worksheets[0].Rows[0].Cells

	if cells[0].Value != "Bold Link" {
		t.Errorf("expected 'Bold Link', got '%s'", cells[0].Value)
	}
	if cells[0].HyperlinkURL != "https://github.com" {
		t.Errorf("expected 'https://github.com', got '%s'", cells[0].HyperlinkURL)
	}
	if !cells[0].Style.Bold {
		t.Error("expected first cell to be bold")
	}

	if cells[1].Value != "Italic Link" {
		t.Errorf("expected 'Italic Link', got '%s'", cells[1].Value)
	}
	if cells[1].HyperlinkURL != "http://example.com" {
		t.Errorf("expected 'http://example.com', got '%s'", cells[1].HyperlinkURL)
	}
	if !cells[1].Style.Italic {
		t.Error("expected second cell to be italic")
	}
}

func TestParseHTML_WithNestedAnchors(t *testing.T) {
	html := `
<table>
	<tr>
		<td><a href="https://outer.com"><a href="https://inner.com">Nested</a></a></td>
	</tr>
</table>
`
	worksheets, err := parseHTML([]byte(html))
	if err != nil {
		t.Fatalf("parseHTML failed: %v", err)
	}

	if len(worksheets) != 1 {
		t.Fatalf("expected 1 worksheet, got %d", len(worksheets))
	}

	cell := worksheets[0].Rows[0].Cells[0]

	// Should capture the first (outer) anchor
	if cell.HyperlinkURL != "https://outer.com" {
		t.Errorf("expected 'https://outer.com' (first anchor), got '%s'", cell.HyperlinkURL)
	}
}
