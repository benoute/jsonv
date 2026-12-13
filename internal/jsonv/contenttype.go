package jsonv

import "strings"

// --- Detection ---

// IsJSONContentType reports whether contentType is a JSON or NDJSON media type
// ("application/json", "application/<subtype>+json", or NDJSON/JSON Lines, with
// optional parameters).
func IsJSONContentType(contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.Trim(mediaType, " \t")

	// Match "application/" case-insensitively without allocating.
	const prefix = "application/"
	if len(mediaType) < len(prefix)+4 || !strings.EqualFold(mediaType[:len(prefix)], prefix) {
		return false
	}

	subtype := mediaType[len(prefix):]
	if strings.EqualFold(subtype, "json") ||
		strings.EqualFold(subtype, "x-ndjson") ||
		strings.EqualFold(subtype, "ndjson") ||
		strings.EqualFold(subtype, "jsonl") ||
		strings.EqualFold(subtype, "jsonlines") ||
		strings.EqualFold(subtype, "json-seq") {
		return true
	}

	// Structured syntax suffix: "<subtype>+json".
	if len(subtype) <= len("+json") || !strings.EqualFold(subtype[len(subtype)-len("+json"):], "+json") {
		return false
	}

	base := subtype[:len(subtype)-len("+json")]
	for i := range len(base) {
		b := base[i]
		isAlphaNum := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
		isSymbol := b == '_' || b == '!' || b == '#' || b == '$' || b == '&' || b == '.' || b == '-' || b == '^' || b == '+'
		if !isAlphaNum && !isSymbol {
			return false
		}
	}

	return true
}
