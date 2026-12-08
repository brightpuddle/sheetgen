package sheetgen

import (
	"testing"
)

func TestParseHyperlinkURL(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		expectedType string
	}{
		{"HTTP URL", "http://example.com", "External"},
		{"HTTPS URL", "https://github.com", "External"},
		{"FTP URL", "ftp://files.example.com", "External"},
		{"Mailto URL", "mailto:user@example.com", "External"},
		{"Internal link", "Sheet2#A1", "Location"},
		{"Internal link with spaces", "My Sheet#B10", "Location"},
		{"Fragment only", "#fragment", "External"}, // Treated as External because it lacks content before #
		{"URL with fragment", "https://example.com#section", "External"},
		{"Relative path", "path/to/file.html", "External"},
		{"File path", "/absolute/path/file.html", "External"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			linkType, _ := parseHyperlinkURL(tt.url)
			if linkType != tt.expectedType {
				t.Errorf("parseHyperlinkURL(%q) returned %q, expected %q", tt.url, linkType, tt.expectedType)
			}
		})
	}
}
