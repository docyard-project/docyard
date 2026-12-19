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
		if got, ok := asciiHost(host); got != want || !ok {
			t.Errorf("asciiHost(%q) = %q, %v; want %q, true", host, got, ok, want)
		}
	}
}

// A label with a combining mark may be decomposed: "exa\u0308mple" is how
// "exämple" reads after NFD, and its punycode (xn--example-hie) is not the
// host a browser resolves for it (xn--exmple-cua). No suggestion is given.
func TestASCIIHostRefusesACombiningMark(t *testing.T) {
	for _, host := range []string{"exa\u0308mple.org", "docs.exa\u0301mple.org"} {
		if got, ok := asciiHost(host); ok {
			t.Errorf("asciiHost(%q) = %q, true; want no suggestion", host, got)
		}
	}
}
