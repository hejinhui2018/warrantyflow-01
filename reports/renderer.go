package reports

import (
	"encoding/json"
	"fmt"
)

func RenderJSON(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }
func RenderLine(row BreachRow) string {
	return fmt.Sprintf("%s active=%.1fh limit=%.1fh", row.ClaimID, row.ActiveHours, row.LimitHours)
}
