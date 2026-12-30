package rust

import (
	"strings"
	"testing"
)

func TestParseRustdocFormatVersion(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []string
	}{
		{"older", `{"format_version": 35, "index": {}}`, []string{"format version 35", "reads format version 61, 62"}},
		{"newer", `{"format_version": 99, "index": {}}`, []string{"format version 99", "reads format version 61, 62", "toolchain"}},
		{"missing", `{"index": {}}`, []string{"no format_version"}},
		{"not json", `nope`, []string{"not rustdoc JSON"}},
	} {
		_, err := ParseRustdoc([]byte(tc.in))
		if err == nil {
			t.Errorf("%s: accepted", tc.name)
			continue
		}
		for _, want := range tc.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error %q lacks %q", tc.name, err, want)
			}
		}
	}
}

func TestParseRustdocNeedsRoot(t *testing.T) {
	if _, err := ParseRustdoc([]byte(`{"format_version": 61, "root": 7, "index": {}}`)); err == nil {
		t.Error("accepted a document whose root is not in the index")
	}
}
