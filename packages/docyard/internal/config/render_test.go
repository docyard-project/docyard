package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The cases are shared with the theme's resolveContentPrerender
// (packages/docyard-theme/nitro/contentPrerender.test.ts), so the command's
// route rule checks and the build agree on which sites prerender every
// content page.
func TestPrerendersEveryContentPage(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "content-prerender.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Mode, Target, ContentRuntime string
			Every                        bool
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range fixture.Cases {
		r := Render{Mode: c.Mode, Target: c.Target, ContentRuntime: c.ContentRuntime}
		if got := r.PrerendersEveryContentPage(); got != c.Every {
			t.Errorf("%s on %s with %s content: PrerendersEveryContentPage() = %v, want %v",
				c.Mode, c.Target, c.ContentRuntime, got, c.Every)
		}
	}
}
