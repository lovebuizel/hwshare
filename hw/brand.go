package hw

import "strings"

// scrubPlaceholder drops empty / OEM filler strings. Keeps real vendor text as-is.
func scrubPlaceholder(s string) string {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	switch lower {
	case "", "to be filled by o.e.m.", "to be filled by o.e.m", "default string",
		"system manufacturer", "system product name", "none", "unknown",
		"manufacturer", "not specified", "n/a", "na", "undefined":
		return ""
	}
	return s
}

func cleanModelName(model string) string {
	model = scrubPlaceholder(model)
	model = strings.ReplaceAll(model, "(R)", "")
	model = strings.ReplaceAll(model, "(TM)", "")
	model = strings.Join(strings.Fields(model), " ")
	return model
}
