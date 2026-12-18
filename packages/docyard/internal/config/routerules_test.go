package config

import (
	"encoding/json"
	"slices"
	"testing"
)

// The schema lists the options a route rule, its cache option, and its
// redirect option accept,
// which validation checks, so the two lists must agree.
func TestSchemaListsTheRouteRuleKeys(t *testing.T) {
	var root struct {
		Properties struct {
			Render struct {
				Properties struct {
					RouteRules struct {
						AdditionalProperties struct {
							Properties map[string]json.RawMessage `json:"properties"`
						} `json:"additionalProperties"`
					} `json:"route_rules"`
				} `json:"properties"`
			} `json:"render"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(schema, &root); err != nil {
		t.Fatal(err)
	}
	rule := root.Properties.Render.Properties.RouteRules.AdditionalProperties.Properties
	got := make([]string, 0, len(rule))
	for key := range rule {
		got = append(got, key)
	}
	slices.Sort(got)
	if want := sortedKeys(routeRuleKeys); !slices.Equal(got, want) {
		t.Errorf("schema route rule keys %v, validation keys %v", got, want)
	}

	var cache struct {
		OneOf []struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"oneOf"`
	}
	if err := json.Unmarshal(rule["cache"], &cache); err != nil {
		t.Fatal(err)
	}
	var cacheGot []string
	for _, option := range cache.OneOf {
		for key := range option.Properties {
			cacheGot = append(cacheGot, key)
		}
	}
	slices.Sort(cacheGot)
	if want := sortedKeys(cacheKeys); !slices.Equal(cacheGot, want) {
		t.Errorf("schema cache keys %v, validation keys %v", cacheGot, want)
	}

	var redirect struct {
		OneOf []struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"oneOf"`
	}
	if err := json.Unmarshal(rule["redirect"], &redirect); err != nil {
		t.Fatal(err)
	}
	var redirectGot []string
	for _, option := range redirect.OneOf {
		for key := range option.Properties {
			redirectGot = append(redirectGot, key)
		}
	}
	slices.Sort(redirectGot)
	if want := sortedKeys(redirectKeys); !slices.Equal(redirectGot, want) {
		t.Errorf("schema redirect keys %v, validation keys %v", redirectGot, want)
	}
}
