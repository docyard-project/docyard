package config

import "testing"

func TestASCIIHost(t *testing.T) {
	for host, want := range map[string]string{
		"exämple.org":         "xn--exmple-cua.org",
		"Exämple.org":         "xn--exmple-cua.org",
		"münchen.de":          "xn--mnchen-3ya.de",
		"docs.bücher.example": "docs.xn--bcher-kva.example",
		"häagen-däzs.example": "xn--hagen-dzs-v2ag.example",
		"example.org":         "example.org",
	} {
		if got := asciiHost(host); got != want {
			t.Errorf("asciiHost(%q) = %q, want %q", host, got, want)
		}
	}
}
