package config

import (
	"strings"
	"testing"
	"time"
)

// Many unknown segments must not make the match take exponential time.
func TestMatchSegmentsWithManyUnknownSegments(t *testing.T) {
	address := strings.Split(strings.Repeat("?/", 40)+"x", "/")
	pattern := strings.Repeat("a/", 40) + "y"
	start := time.Now()
	if patternMatches("/"+pattern, address) {
		t.Error("matched a pattern that ends in a name the address does not")
	}
	if !patternMatches("/"+strings.Repeat("a/", 40)+"x", address) {
		t.Error("did not match through unknown segments")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("took %s", elapsed)
	}
}
