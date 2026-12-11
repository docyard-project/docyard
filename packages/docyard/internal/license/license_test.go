package license

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseExpressionReadsOneOperator(t *testing.T) {
	cases := []struct {
		in  string
		ids []string
		op  string
	}{
		{"", nil, ""},
		{"MIT", []string{"MIT"}, ""},
		{"MIT OR Apache-2.0", []string{"MIT", "Apache-2.0"}, "OR"},
		{"MIT AND Apache-2.0", []string{"MIT", "Apache-2.0"}, "AND"},
	}
	for _, c := range cases {
		ids, op, err := ParseExpression(c.in)
		if err != nil {
			t.Errorf("ParseExpression(%q): %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(ids, c.ids) || op != c.op {
			t.Errorf("ParseExpression(%q) = %v %q, want %v %q", c.in, ids, op, c.ids, c.op)
		}
	}
}

func TestParseExpressionRejectsWhatItCannotRead(t *testing.T) {
	cases := map[string]string{
		"MIT OR":                  "expected a license",
		"(MIT OR Apache-2.0)":     "parentheses",
		"MIT OR FOO":              `"FOO" is not a known license`,
		"MIT OR Apache-2.0 AND X": "one operator",
		"mit":                     `"mit" is not a known license`,
		"MIT Apache-2.0":          "OR or AND",
		"MIT OR MIT":              "twice",
		"MIT  OR Apache-2.0":      "single spaces",
	}
	for in, want := range cases {
		_, _, err := ParseExpression(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseExpression(%q) = %v, want an error about %q", in, err, want)
		}
	}
}

func TestLookupGivesNameAndCanonicalLink(t *testing.T) {
	info, ok := Lookup("CC-BY-4.0")
	if !ok || info.Name != "Creative Commons Attribution 4.0" || !strings.HasPrefix(info.URL, "https://creativecommons.org/") {
		t.Errorf("CC-BY-4.0: %+v, %v", info, ok)
	}
	if _, ok := Lookup("Nope-1.0"); ok {
		t.Error("an unknown identifier must not be found")
	}
}

func TestDetectRecognizesCommonTexts(t *testing.T) {
	mit := "MIT License\n\nPermission is hereby granted, free of charge, to any person obtaining a copy\n" +
		"The above copyright notice and this permission notice shall be included in all copies"
	apache := "                                 Apache License\n                           Version 2.0, January 2004\n" +
		"   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION"
	cases := map[string]string{
		mit:    "MIT",
		apache: "Apache-2.0",
		// MIT-0 and the Boost license share the opening grant but not the notice condition.
		"MIT No Attribution\n\nPermission is hereby granted, free of charge, to any person":    "",
		"Boost Software License - Version 1.0\n\nPermission is hereby granted, free of charge": "",
		// A notice that mentions the Apache license is not the license.
		"This product is licensed under the Apache License, Version 2.0.": "",
		"Some other text entirely":                                        "",
	}
	for text, want := range cases {
		if got := Detect(text); got != want {
			t.Errorf("Detect(%.30q) = %q, want %q", text, got, want)
		}
	}
}
