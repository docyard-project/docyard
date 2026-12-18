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
	// The match runs apart, so one that takes exponential time fails the
	// test instead of hanging it.
	done := make(chan [2]bool, 1)
	go func() {
		done <- [2]bool{
			patternMatches("/"+pattern, address),
			patternMatches("/"+strings.Repeat("a/", 40)+"x", address),
		}
	}()
	select {
	case got := <-done:
		if got[0] {
			t.Error("matched a pattern that ends in a name the address does not")
		}
		if !got[1] {
			t.Error("did not match through unknown segments")
		}
	case <-time.After(time.Second):
		t.Fatal("the match took longer than a second")
	}
}
