package sheetgen

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/cockroachdb/errors"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Worksheet represents a parsed worksheet with cells and metadata
type Worksheet struct {
	Name    string
	Rows    []Row
	Columns []Column
}

// Row represents a table row
type Row struct {
	Cells []Cell
}

// Cell represents a table cell with content and styling
type Cell struct {
	Value        string
	Rowspan      int
	Colspan      int
	Style        CellStyle
	HyperlinkURL string // URL for hyperlinks (internal: "worksheet#cell" or external: "http://...")
}

// CellStyle represents styling for a cell
type CellStyle struct {
	Bold   bool
	Italic bool
}

// Column represents column metadata
type Column struct {
	Width float64 // Width in Excel units
}

// parseHTML extracts worksheets from HTML content
func parseHTML(htmlContent []byte) ([]Worksheet, error) {
	doc, err := html.Parse(bytes.NewReader(htmlContent))
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse HTML")
	}

	var worksheets []Worksheet
	var parseTable func(*html.Node)

	parseTable = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.Table {
			ws := parseTableNode(n)
			worksheets = append(worksheets, ws)
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			parseTable(c)
		}
	}

	parseTable(doc)
	return worksheets, nil
}

// parseTableNode extracts a worksheet from a table element
func parseTableNode(tableNode *html.Node) Worksheet {
	ws := Worksheet{
		Name: getWorksheetName(tableNode),
	}

	// Parse colgroup for column widths
	ws.Columns = parseColGroup(tableNode)

	// Parse tbody or table children for rows
	var tbody *html.Node
	for c := tableNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == atom.Tbody {
			tbody = c
			break
		}
	}

	// If no tbody, parse table children directly
	if tbody == nil {
		tbody = tableNode
	}

	// Parse rows
	for c := tbody.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == atom.Tr {
			row := parseRow(c)
			ws.Rows = append(ws.Rows, row)
		}
	}

	return ws
}

// getWorksheetName extracts the worksheet name from data-worksheet attribute
func getWorksheetName(node *html.Node) string {
	for _, attr := range node.Attr {
		if attr.Key == "data-worksheet" {
			return attr.Val
		}
	}
	return "Sheet1"
}

// parseColGroup extracts column width information
func parseColGroup(tableNode *html.Node) []Column {
	var columns []Column

	for c := tableNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == atom.Colgroup {
			for col := c.FirstChild; col != nil; col = col.NextSibling {
				if col.Type == html.ElementNode && col.DataAtom == atom.Col {
					width := getColWidth(col)
					columns = append(columns, Column{Width: width})
				}
			}
			break
		}
	}

	return columns
}

// getColWidth extracts width from col element
func getColWidth(colNode *html.Node) float64 {
	for _, attr := range colNode.Attr {
		if attr.Key == "width" {
			// Try to parse as number
			if width, err := strconv.ParseFloat(attr.Val, 64); err == nil {
				return width
			}
		}
	}
	return 0 // Default width (Excel will auto-size)
}

// parseRow extracts cells from a table row
func parseRow(rowNode *html.Node) Row {
	var row Row

	for c := rowNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.DataAtom == atom.Td || c.DataAtom == atom.Th) {
			cell := parseCell(c)
			row.Cells = append(row.Cells, cell)
		}
	}

	return row
}

// parseCell extracts cell content and attributes
func parseCell(cellNode *html.Node) Cell {
	cell := Cell{
		Rowspan: 1,
		Colspan: 1,
	}

	// Parse rowspan and colspan
	for _, attr := range cellNode.Attr {
		switch attr.Key {
		case "rowspan":
			if val, err := strconv.Atoi(attr.Val); err == nil {
				cell.Rowspan = val
			}
		case "colspan":
			if val, err := strconv.Atoi(attr.Val); err == nil {
				cell.Colspan = val
			}
		}
	}

	// Extract text content, styling, and hyperlink
	cell.Value, cell.Style, cell.HyperlinkURL = extractTextStyleAndHyperlink(cellNode)

	return cell
}

// extractTextStyleAndHyperlink recursively extracts text, determines styling, and finds hyperlink URL
func extractTextStyleAndHyperlink(n *html.Node) (string, CellStyle, string) {
	var text strings.Builder
	style := CellStyle{}
	hyperlinkURL := ""
	foundAnchor := false // Track if we've already found an anchor to prevent nested anchor capture

	var traverse func(*html.Node, CellStyle)
	traverse = func(node *html.Node, currentStyle CellStyle) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		} else if node.Type == html.ElementNode {
			// Check for anchor elements to extract href (only capture the first anchor)
			if node.DataAtom == atom.A && !foundAnchor {
				// Extract href attribute
				for _, attr := range node.Attr {
					if attr.Key == "href" {
						hyperlinkURL = attr.Val
						foundAnchor = true
						break
					}
				}
			}

			// Check for styling elements
			switch node.DataAtom {
			case atom.B, atom.Strong:
				currentStyle.Bold = true
			case atom.I, atom.Em:
				currentStyle.Italic = true
			}

			// Process children
			for c := node.FirstChild; c != nil; c = c.NextSibling {
				traverse(c, currentStyle)
			}

			// Update global style if any styling was found
			if currentStyle.Bold {
				style.Bold = true
			}
			if currentStyle.Italic {
				style.Italic = true
			}
		}
	}

	traverse(n, style)
	return strings.TrimSpace(text.String()), style, hyperlinkURL
}
