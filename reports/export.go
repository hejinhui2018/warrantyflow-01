package reports

import "strings"

func ExportLines(rows []BreachRow) string {
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, RenderLine(r))
	}
	return strings.Join(lines, "\n")
}
