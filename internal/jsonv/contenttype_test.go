package jsonv

import "testing"

func TestIsJSONContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		want        bool
	}{
		{"plain application/json", "application/json", true},
		{"hal+json", "application/hal+json", true},
		{"jrd+json", "application/jrd+json", true},
		{"ld+json", "application/ld+json", true},
		{"vnd.collection+json", "application/vnd.collection+json", true},
		{"vnd.XYZ-v1+json", "application/vnd.XYZ-v1+json", true},
		{"charset utf-8", "application/json; charset=utf-8", true},
		{"extra spaces before charset", "application/json;  charset=utf-8", true},
		{"spaces around media type", "  application/json ; charset=utf-8", true},
		{"hal+json with charset", "application/hal+json; charset=utf-8", true},
		{"vnd with charset", "application/vnd.collection+json; charset=utf-8", true},
		{"windows-1252 charset", "application/json; charset=windows-1252", true},
		{"uppercase media type", "Application/JSON; charset=utf-8", true},
		{"uppercase suffix", "APPLICATION/PROBLEM+JSON", true},
		{"x-ndjson", "application/x-ndjson", true},
		{"ndjson with charset", "application/ndjson; charset=utf-8", true},
		{"jsonl", "application/jsonl", true},
		{"jsonlines", "application/jsonlines", true},
		{"json-seq", "application/json-seq", true},
		{"text/html", "text/html", false},
		{"text/json", "text/json", false},
		{"text/text", "text/text", false},
		{"empty", "", false},
		{"empty structured prefix", "application/+json", false},
		{"non-json suffix", "application/json2", false},
		{"notjson", "application/notjson", false},
		{"space in subtype", "application/bad type+json", false},
		{"application/xml", "application/xml", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsJSONContentType(tt.contentType); got != tt.want {
				t.Errorf("IsJSONContentType(%q) = %v, want %v", tt.contentType, got, tt.want)
			}
		})
	}
}
