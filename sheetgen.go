package sheetgen

import (
	"io"
	"os"

	"github.com/cockroachdb/errors"
	"github.com/rs/zerolog/log"
)

// GenerateOptions contains options for generating an Excel workbook from HTML
type GenerateOptions struct {
	InputHTML    string // Path to input HTML file
	OutputXLSX   string // Path to output Excel file
	TemplateXLSX string // Optional path to template Excel file
}

// Generate creates an Excel workbook from HTML input
func Generate(opts GenerateOptions) error {
	log.Debug().
		Str("input", opts.InputHTML).
		Str("output", opts.OutputXLSX).
		Str("template", opts.TemplateXLSX).
		Msg("Starting Excel generation")

	// Read HTML input
	htmlFile, err := os.Open(opts.InputHTML)
	if err != nil {
		return errors.Wrapf(err, "failed to open input HTML file")
	}
	defer htmlFile.Close()

	htmlContent, err := io.ReadAll(htmlFile)
	if err != nil {
		return errors.Wrapf(err, "failed to read HTML content")
	}

	// Generate workbook from HTML
	gen := NewGenerator(opts.TemplateXLSX)
	if err := gen.ParseHTML(htmlContent); err != nil {
		return errors.Wrapf(err, "failed to parse HTML")
	}

	if err := gen.GenerateExcel(opts.OutputXLSX); err != nil {
		return errors.Wrapf(err, "failed to generate Excel file")
	}

	log.Debug().
		Str("output", opts.OutputXLSX).
		Msg("Excel workbook generated successfully")

	return nil
}

// GenerateFromReader creates an Excel workbook from an HTML reader
func GenerateFromReader(htmlReader io.Reader, outputPath string, templatePath string) error {
	htmlContent, err := io.ReadAll(htmlReader)
	if err != nil {
		return errors.Wrapf(err, "failed to read HTML content")
	}

	gen := NewGenerator(templatePath)
	if err := gen.ParseHTML(htmlContent); err != nil {
		return errors.Wrapf(err, "failed to parse HTML")
	}

	if err := gen.GenerateExcel(outputPath); err != nil {
		return errors.Wrapf(err, "failed to generate Excel file")
	}

	return nil
}
