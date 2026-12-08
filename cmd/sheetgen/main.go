package main

import (
	"os"

	"github.com/brightpuddle/sheetgen"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

func main() {
	// Setup console logging
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	var rootCmd = &cobra.Command{
		Use:   "sheetgen",
		Short: "sheetgen - Generate Excel workbooks from HTML",
		Long: `sheetgen is a declarative Excel generation tool that converts HTML to XLSX format.
It allows you to use HTML tables with custom attributes to define worksheets, 
cell merging, column widths, and styling.`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	var generateCmd = &cobra.Command{
		Use:   "generate [input.html] [output.xlsx]",
		Short: "Generate an Excel workbook from HTML input",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			inputFile := args[0]
			outputFile := args[1]
			templateFile, _ := cmd.Flags().GetString("template")

			opts := sheetgen.GenerateOptions{
				InputHTML:    inputFile,
				OutputXLSX:   outputFile,
				TemplateXLSX: templateFile,
			}

			return sheetgen.Generate(opts)
		},
	}

	generateCmd.Flags().StringP("template", "t", "", "Optional Excel template file to adopt styles from")
	rootCmd.AddCommand(generateCmd)

	if err := rootCmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("Command execution failed")
	}
}
