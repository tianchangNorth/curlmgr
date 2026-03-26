package source

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		kind Kind
	}{
		{"https://example.com/tool.tar.gz", KindURL},
		{"owner/repo", KindGitHub},
		{"jq", KindManifest},
	}
	for _, tt := range tests {
		got, err := Parse(tt.in)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", tt.in, err)
		}
		if got.Kind != tt.kind {
			t.Fatalf("Parse(%q) kind=%s want=%s", tt.in, got.Kind, tt.kind)
		}
	}
}
