package sheetgen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestGenerate_Integration(t *testing.T) {
	// Create temporary directory for test files
	tmpDir := t.TempDir()
	inputHTML := filepath.Join(tmpDir, "test.html")
	outputXLSX := filepath.Join(tmpDir, "output.xlsx")

	// Create test HTML file
	htmlContent := `
<!DOCTYPE html>
<html>
<body>
	<table data-worksheet="TestSheet">
		<colgroup>
			<col width="20">
			<col width="30">
		</colgroup>
		<tr>
			<td><b>Header 1</b></td>
			<td><i>Header 2</i></td>
		</tr>
		<tr>
			<td colspan="2">Merged Cell</td>
		</tr>
		<tr>
			<td>Value 1</td>
			<td>Value 2</td>
		</tr>
	</table>
</body>
</html>
`
	if err := os.WriteFile(inputHTML, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("Failed to write test HTML: %v", err)
	}

	// Generate Excel file
	opts := GenerateOptions{
		InputHTML:  inputHTML,
		OutputXLSX: outputXLSX,
	}

	if err := Generate(opts); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Verify the output file exists
	if _, err := os.Stat(outputXLSX); os.IsNotExist(err) {
		t.Fatal("Output XLSX file was not created")
	}

	// Open and verify the Excel file
	f, err := excelize.OpenFile(outputXLSX)
	if err != nil {
		t.Fatalf("Failed to open output XLSX: %v", err)
	}
	defer f.Close()

	// Check worksheet exists
	sheets := f.GetSheetList()
	found := false
	for _, sheet := range sheets {
		if sheet == "TestSheet" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected worksheet 'TestSheet' not found. Sheets: %v", sheets)
	}

	// Verify cell values
	val, err := f.GetCellValue("TestSheet", "A1")
	if err != nil {
		t.Fatalf("Failed to get cell A1: %v", err)
	}
	if val != "Header 1" {
		t.Errorf("Expected 'Header 1' in A1, got '%s'", val)
	}

	val, err = f.GetCellValue("TestSheet", "B1")
	if err != nil {
		t.Fatalf("Failed to get cell B1: %v", err)
	}
	if val != "Header 2" {
		t.Errorf("Expected 'Header 2' in B1, got '%s'", val)
	}

	// Verify merged cell
	val, err = f.GetCellValue("TestSheet", "A2")
	if err != nil {
		t.Fatalf("Failed to get cell A2: %v", err)
	}
	if val != "Merged Cell" {
		t.Errorf("Expected 'Merged Cell' in A2, got '%s'", val)
	}
}

func TestGenerate_MultipleWorksheets(t *testing.T) {
	tmpDir := t.TempDir()
	inputHTML := filepath.Join(tmpDir, "test.html")
	outputXLSX := filepath.Join(tmpDir, "output.xlsx")

	htmlContent := `
<html>
<body>
	<table data-worksheet="Sheet1">
		<tr><td>Data 1</td></tr>
	</table>
	<table data-worksheet="Sheet2">
		<tr><td>Data 2</td></tr>
	</table>
	<table data-worksheet="Sheet3">
		<tr><td>Data 3</td></tr>
	</table>
</body>
</html>
`
	if err := os.WriteFile(inputHTML, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("Failed to write test HTML: %v", err)
	}

	opts := GenerateOptions{
		InputHTML:  inputHTML,
		OutputXLSX: outputXLSX,
	}

	if err := Generate(opts); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	f, err := excelize.OpenFile(outputXLSX)
	if err != nil {
		t.Fatalf("Failed to open output XLSX: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	expectedSheets := []string{"Sheet1", "Sheet2", "Sheet3"}

	if len(sheets) != len(expectedSheets) {
		t.Fatalf("Expected %d sheets, got %d: %v", len(expectedSheets), len(sheets), sheets)
	}

	for _, expected := range expectedSheets {
		found := false
		for _, sheet := range sheets {
			if sheet == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected worksheet '%s' not found", expected)
		}
	}
}

func TestGenerate_FileNotFound(t *testing.T) {
	opts := GenerateOptions{
		InputHTML:  "/nonexistent/file.html",
		OutputXLSX: "/tmp/output.xlsx",
	}

	err := Generate(opts)
	if err == nil {
		t.Fatal("Expected error for nonexistent input file, got nil")
	}
}

func TestGenerate_WithExternalHyperlinks(t *testing.T) {
	tmpDir := t.TempDir()
	inputHTML := filepath.Join(tmpDir, "test.html")
	outputXLSX := filepath.Join(tmpDir, "output.xlsx")

	htmlContent := `
<!DOCTYPE html>
<html>
<body>
	<table data-worksheet="Links">
		<tr>
			<td><a href="https://github.com">GitHub</a></td>
			<td><a href="http://example.com">Example Site</a></td>
		</tr>
	</table>
</body>
</html>
`
	if err := os.WriteFile(inputHTML, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("Failed to write test HTML: %v", err)
	}

	opts := GenerateOptions{
		InputHTML:  inputHTML,
		OutputXLSX: outputXLSX,
	}

	if err := Generate(opts); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Verify the output file exists
	if _, err := os.Stat(outputXLSX); os.IsNotExist(err) {
		t.Fatal("Output XLSX file was not created")
	}

	// Open and verify the Excel file
	f, err := excelize.OpenFile(outputXLSX)
	if err != nil {
		t.Fatalf("Failed to open output XLSX: %v", err)
	}
	defer f.Close()

	// Verify cell values
	val, err := f.GetCellValue("Links", "A1")
	if err != nil {
		t.Fatalf("Failed to get cell A1: %v", err)
	}
	if val != "GitHub" {
		t.Errorf("Expected 'GitHub' in A1, got '%s'", val)
	}

	// Verify hyperlinks
	link, _, err := f.GetCellHyperLink("Links", "A1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from A1: %v", err)
	}
	if !link {
		t.Error("Expected hyperlink in A1")
	}

	link, _, err = f.GetCellHyperLink("Links", "B1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from B1: %v", err)
	}
	if !link {
		t.Error("Expected hyperlink in B1")
	}
}

func TestGenerate_WithInternalHyperlinks(t *testing.T) {
	tmpDir := t.TempDir()
	inputHTML := filepath.Join(tmpDir, "test.html")
	outputXLSX := filepath.Join(tmpDir, "output.xlsx")

	htmlContent := `
<html>
<body>
	<table data-worksheet="Sheet1">
		<tr>
			<td><a href="Sheet2#A1">Go to Sheet2</a></td>
		</tr>
	</table>
	<table data-worksheet="Sheet2">
		<tr>
			<td>Target Cell</td>
		</tr>
	</table>
</body>
</html>
`
	if err := os.WriteFile(inputHTML, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("Failed to write test HTML: %v", err)
	}

	opts := GenerateOptions{
		InputHTML:  inputHTML,
		OutputXLSX: outputXLSX,
	}

	if err := Generate(opts); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Open and verify the Excel file
	f, err := excelize.OpenFile(outputXLSX)
	if err != nil {
		t.Fatalf("Failed to open output XLSX: %v", err)
	}
	defer f.Close()

	// Verify cell value
	val, err := f.GetCellValue("Sheet1", "A1")
	if err != nil {
		t.Fatalf("Failed to get cell A1: %v", err)
	}
	if val != "Go to Sheet2" {
		t.Errorf("Expected 'Go to Sheet2' in A1, got '%s'", val)
	}

	// Verify internal hyperlink exists
	link, _, err := f.GetCellHyperLink("Sheet1", "A1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from A1: %v", err)
	}
	if !link {
		t.Error("Expected internal hyperlink in A1")
	}
}

func TestGenerate_WithMixedHyperlinks(t *testing.T) {
	tmpDir := t.TempDir()
	inputHTML := filepath.Join(tmpDir, "test.html")
	outputXLSX := filepath.Join(tmpDir, "output.xlsx")

	htmlContent := `
<html>
<body>
	<table data-worksheet="TestSheet">
		<tr>
			<td><a href="https://github.com"><b>External Link</b></a></td>
			<td><a href="Sheet2#B2"><i>Internal Link</i></a></td>
			<td>No Link</td>
		</tr>
	</table>
</body>
</html>
`
	if err := os.WriteFile(inputHTML, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("Failed to write test HTML: %v", err)
	}

	opts := GenerateOptions{
		InputHTML:  inputHTML,
		OutputXLSX: outputXLSX,
	}

	if err := Generate(opts); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Open and verify the Excel file
	f, err := excelize.OpenFile(outputXLSX)
	if err != nil {
		t.Fatalf("Failed to open output XLSX: %v", err)
	}
	defer f.Close()

	// Verify cell with external link
	val, err := f.GetCellValue("TestSheet", "A1")
	if err != nil {
		t.Fatalf("Failed to get cell A1: %v", err)
	}
	if val != "External Link" {
		t.Errorf("Expected 'External Link' in A1, got '%s'", val)
	}

	link, _, err := f.GetCellHyperLink("TestSheet", "A1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from A1: %v", err)
	}
	if !link {
		t.Error("Expected hyperlink in A1")
	}

	// Verify cell with internal link
	val, err = f.GetCellValue("TestSheet", "B1")
	if err != nil {
		t.Fatalf("Failed to get cell B1: %v", err)
	}
	if val != "Internal Link" {
		t.Errorf("Expected 'Internal Link' in B1, got '%s'", val)
	}

	link, _, err = f.GetCellHyperLink("TestSheet", "B1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from B1: %v", err)
	}
	if !link {
		t.Error("Expected hyperlink in B1")
	}

	// Verify cell without link
	val, err = f.GetCellValue("TestSheet", "C1")
	if err != nil {
		t.Fatalf("Failed to get cell C1: %v", err)
	}
	if val != "No Link" {
		t.Errorf("Expected 'No Link' in C1, got '%s'", val)
	}

	link, _, err = f.GetCellHyperLink("TestSheet", "C1")
	if err != nil {
		t.Fatalf("Failed to get hyperlink from C1: %v", err)
	}
	if link {
		t.Error("Did not expect hyperlink in C1")
	}
}
