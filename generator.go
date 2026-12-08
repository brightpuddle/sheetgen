package sheetgen

import (
	"strings"

	"github.com/cockroachdb/errors"
	"github.com/rs/zerolog/log"
	"github.com/xuri/excelize/v2"
)

// Generator handles the conversion from HTML to Excel
type Generator struct {
	worksheets   []Worksheet
	templatePath string
}

// NewGenerator creates a new generator instance
func NewGenerator(templatePath string) *Generator {
	return &Generator{
		templatePath: templatePath,
	}
}

// ParseHTML parses HTML content into internal worksheet representation
func (g *Generator) ParseHTML(htmlContent []byte) error {
	worksheets, err := parseHTML(htmlContent)
	if err != nil {
		return errors.Wrap(err, "failed to parse HTML")
	}

	g.worksheets = worksheets
	log.Debug().Int("count", len(worksheets)).Msg("Parsed worksheets")

	return nil
}

// GenerateExcel creates an Excel file from the parsed worksheets
func (g *Generator) GenerateExcel(outputPath string) error {
	var f *excelize.File
	var err error

	// Load template if provided, otherwise create new workbook
	if g.templatePath != "" {
		f, err = excelize.OpenFile(g.templatePath)
		if err != nil {
			return errors.Wrap(err, "failed to open template file")
		}
		log.Debug().Str("template", g.templatePath).Msg("Loaded template file")
	} else {
		f = excelize.NewFile()
		log.Debug().Msg("Created new workbook")
	}
	defer func() {
		if err := f.Close(); err != nil {
			log.Warn().Err(err).Msg("Failed to close workbook")
		}
	}()

	// Create styles for bold and italic
	boldStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})
	if err != nil {
		return errors.Wrap(err, "failed to create bold style")
	}

	italicStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Italic: true},
	})
	if err != nil {
		return errors.Wrap(err, "failed to create italic style")
	}

	boldItalicStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Italic: true},
	})
	if err != nil {
		return errors.Wrap(err, "failed to create bold-italic style")
	}

	// Process each worksheet
	for i, ws := range g.worksheets {
		sheetName := ws.Name

		// Create new sheet or use existing
		if i == 0 && g.templatePath == "" {
			// Rename default sheet
			f.SetSheetName("Sheet1", sheetName)
		} else {
			// Create new sheet
			_, err := f.NewSheet(sheetName)
			if err != nil {
				return errors.Wrapf(err, "failed to create sheet %s", sheetName)
			}
		}

		log.Debug().
			Str("sheet", sheetName).
			Int("rows", len(ws.Rows)).
			Msg("Processing worksheet")

		// Set column widths
		for colIdx, col := range ws.Columns {
			if col.Width > 0 {
				colName, err := excelize.ColumnNumberToName(colIdx + 1)
				if err != nil {
					return errors.Wrapf(err, "failed to get column name for index %d", colIdx)
				}
				if err := f.SetColWidth(sheetName, colName, colName, col.Width); err != nil {
					return errors.Wrapf(err, "failed to set column width for %s", colName)
				}
			}
		}

		// Write cells
		for rowIdx, row := range ws.Rows {
			colIdx := 0
			for _, cell := range row.Cells {
				// Get cell address
				cellAddr, err := excelize.CoordinatesToCellName(colIdx+1, rowIdx+1)
				if err != nil {
					return errors.Wrapf(
						err,
						"failed to get cell address for row %d, col %d",
						rowIdx,
						colIdx,
					)
				}

				// Set cell value
				if err := f.SetCellValue(sheetName, cellAddr, cell.Value); err != nil {
					return errors.Wrapf(err, "failed to set cell value at %s", cellAddr)
				}

				// Apply styling
				styleID := 0
				if cell.Style.Bold && cell.Style.Italic {
					styleID = boldItalicStyle
				} else if cell.Style.Bold {
					styleID = boldStyle
				} else if cell.Style.Italic {
					styleID = italicStyle
				}

				if styleID > 0 {
					if err := f.SetCellStyle(sheetName, cellAddr, cellAddr, styleID); err != nil {
						return errors.Wrapf(err, "failed to set cell style at %s", cellAddr)
					}
				}

				// Handle hyperlinks
				if cell.HyperlinkURL != "" {
					linkType, link := parseHyperlinkURL(cell.HyperlinkURL)
					if err := f.SetCellHyperLink(sheetName, cellAddr, link, linkType); err != nil {
						return errors.Wrapf(err, "failed to set hyperlink at %s", cellAddr)
					}
				}

				// Handle merging
				if cell.Rowspan > 1 || cell.Colspan > 1 {
					endRow := rowIdx + cell.Rowspan
					endCol := colIdx + cell.Colspan
					endCellAddr, err := excelize.CoordinatesToCellName(endCol, endRow)
					if err != nil {
						return errors.Wrapf(err, "failed to get end cell address for merge")
					}

					if err := f.MergeCell(sheetName, cellAddr, endCellAddr); err != nil {
						return errors.Wrapf(
							err,
							"failed to merge cells %s:%s",
							cellAddr,
							endCellAddr,
						)
					}
				}

				colIdx += cell.Colspan
			}
		}
	}

	// Save the file
	if err := f.SaveAs(outputPath); err != nil {
		return errors.Wrap(err, "failed to save Excel file")
	}

	log.Debug().
		Str("output", outputPath).
		Int("sheets", len(g.worksheets)).
		Msg("Excel file saved successfully")

	return nil
}

// parseHyperlinkURL determines the type and format of a hyperlink URL
// Returns linkType ("Location" for internal, "External" for external) and the link URL
func parseHyperlinkURL(url string) (string, string) {
	// Check if it's an external URL (starts with a protocol scheme)
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") ||
		strings.HasPrefix(url, "ftp://") || strings.HasPrefix(url, "mailto:") {
		return "External", url
	}

	// Check if it's an internal link (format: "worksheet#cell")
	// Internal links should contain a # character and have content before and after it
	if strings.Contains(url, "#") {
		parts := strings.SplitN(url, "#", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			// This is an internal link with proper format
			return "Location", url
		}
	}

	// Default to external for any other format (e.g., relative URLs, file paths)
	return "External", url
}
