package notebook

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// NotebookCell represents a raw cell from a .ipynb JSON file.
type NotebookCell struct {
	CellType       string          `json:"cell_type"`
	ExecutionCount *int            `json:"execution_count"`
	Source         interface{}     `json:"source"`
	Outputs        []CellOutput    `json:"outputs"`
}

// CellOutput represents cell execution artifacts (stream, display_data, etc.).
type CellOutput struct {
	OutputType string                 `json:"output_type"`
	Text       interface{}            `json:"text"`
	Data       map[string]interface{} `json:"data"`
	Traceback  []string               `json:"traceback"`
}

// JupyterNotebook is the root structure of a Jupyter Notebook.
type JupyterNotebook struct {
	Cells         []NotebookCell         `json:"cells"`
	Metadata      map[string]interface{} `json:"metadata"`
	NBFormat      int                    `json:"nbformat"`
	NBFormatMinor int                    `json:"nbformat_minor"`
}

// ParsedBlock represents processed contents ready for document assembly.
type ParsedBlock struct {
	Type        string     `json:"type"`
	Content     string     `json:"content,omitempty"`
	Language    string     `json:"language,omitempty"`
	Stdout      string     `json:"stdout,omitempty"`
	Stderr      string     `json:"stderr,omitempty"`
	ImagesB64   []string   `json:"images_b64,omitempty"`
	TableData   *TableGrid `json:"table_data,omitempty"`
}

// TableGrid represents extracted tabular rows and headers.
type TableGrid struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

// ParseNotebookFile reads and parses a Jupyter notebook into structured content blocks.
func ParseNotebookFile(filePath string) ([]ParsedBlock, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read notebook: %w", err)
	}

	var nb JupyterNotebook
	if err := json.Unmarshal(data, &nb); err != nil {
		return nil, fmt.Errorf("invalid .ipynb format: %w", err)
	}

	var parsed []ParsedBlock

	for _, cell := range nb.Cells {
		sourceText := joinSource(cell.Source)
		if strings.TrimSpace(sourceText) == "" {
			continue
		}

		switch cell.CellType {
		case "markdown":
			parsed = append(parsed, ParsedBlock{
				Type:    "markdown",
				Content: sourceText,
			})

		case "code":
			codeBlock := ParsedBlock{
				Type:     "code",
				Content:  sourceText,
				Language: "python",
			}

			var stdoutParts []string
			var stderrParts []string
			var images []string
			var table *TableGrid

			for _, out := range cell.Outputs {
				// 1. Text streams
				if out.Text != nil {
					streamText := joinSource(out.Text)
					stdoutParts = append(stdoutParts, streamText)
				}

				// 2. Traceback errors
				if len(out.Traceback) > 0 {
					cleanTrace := stripANSI(strings.Join(out.Traceback, "\n"))
					stderrParts = append(stderrParts, cleanTrace)
				}

				// 3. Rich outputs (Images, HTML tables)
				if out.Data != nil {
					// PNG Image
					if imgRaw, exists := out.Data["image/png"]; exists {
						if imgStr, ok := imgRaw.(string); ok {
							// strip potential newlines in base64 string
							cleaned := strings.ReplaceAll(imgStr, "\n", "")
							images = append(images, cleaned)
						}
					}

					// HTML Table (e.g. Pandas DataFrame)
					if htmlRaw, exists := out.Data["text/html"]; exists {
						htmlStr := joinSource(htmlRaw)
						parsedTable := parseHTMLTable(htmlStr)
						if parsedTable != nil {
							table = parsedTable
						}
					}
				}
			}

			codeBlock.Stdout = strings.Join(stdoutParts, "")
			codeBlock.Stderr = strings.Join(stderrParts, "")
			codeBlock.ImagesB64 = images
			codeBlock.TableData = table

			parsed = append(parsed, codeBlock)
		}
	}

	return parsed, nil
}

// joinSource handles JSON source fields which may be a single string or an array of string lines.
func joinSource(src interface{}) string {
	if src == nil {
		return ""
	}
	switch v := src.(type) {
	case string:
		return v
	case []interface{}:
		var b strings.Builder
		for _, item := range v {
			if s, ok := item.(string); ok {
				b.WriteString(s)
			}
		}
		return b.String()
	default:
		return ""
	}
}

// stripANSI removes terminal color escape sequences from traceback strings.
func stripANSI(str string) string {
	ansiRegex := regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	return ansiRegex.ReplaceAllString(str, "")
}

// parseHTMLTable extracts headers and cell data from simple Pandas/Jupyter HTML table strings.
func parseHTMLTable(html string) *TableGrid {
	if !strings.Contains(html, "<table") {
		return nil
	}

	grid := &TableGrid{
		Headers: []string{},
		Rows:    [][]string{},
	}

	// Simple regex parsing for table tags
	thRegex := regexp.MustCompile(`(?i)<th[^>]*>(.*?)</th>`)
	trRegex := regexp.MustCompile(`(?i)<tr[^>]*>(.*?)</tr>`)
	tdRegex := regexp.MustCompile(`(?i)<td[^>]*>(.*?)</td>`)
	tagStrip := regexp.MustCompile(`<[^>]*>`)

	trMatches := trRegex.FindAllStringSubmatch(html, -1)
	for _, tr := range trMatches {
		rowContent := tr[1]

		// Check if it's a header row
		thMatches := thRegex.FindAllStringSubmatch(rowContent, -1)
		if len(thMatches) > 0 && len(grid.Headers) == 0 {
			for _, th := range thMatches {
				clean := strings.TrimSpace(tagStrip.ReplaceAllString(th[1], ""))
				grid.Headers = append(grid.Headers, clean)
			}
			continue
		}

		// Check if it's a data row
		tdMatches := tdRegex.FindAllStringSubmatch(rowContent, -1)
		if len(tdMatches) > 0 {
			var row []string
			for _, td := range tdMatches {
				clean := strings.TrimSpace(tagStrip.ReplaceAllString(td[1], ""))
				row = append(row, clean)
			}
			grid.Rows = append(grid.Rows, row)
		}
	}

	if len(grid.Headers) == 0 && len(grid.Rows) == 0 {
		return nil
	}

	return grid
}
