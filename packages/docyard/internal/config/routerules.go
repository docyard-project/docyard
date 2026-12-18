package config

import (
	"fmt"
	"slices"
	"strings"
)

// routeRuleKeys are the options of a render.route_rules entry, each with the
// check of its value. They are the Nitro route rules a documentation site
// uses, plus ssr, which Nuxt adds to them. The values reach Nitro unchanged.
var routeRuleKeys = map[string]func(path string, v any, fail failer){
	"prerender": checkBool,
	"ssr":       checkBool,
	"cors":      checkBool,
	"headers":   checkHeaders,
	"redirect":  checkRedirect,
	"cache":     checkCache,
	"swr":       checkSeconds,
}

// validateRouteRules checks the options of every render.route_rules entry.
func validateRouteRules(rules map[string]map[string]any, fail failer) {
	for _, pattern := range sortedKeys(rules) {
		rule := rules[pattern]
		path := fmt.Sprintf("render.route_rules.%q", pattern)
		for _, key := range sortedKeys(rule) {
			check, ok := routeRuleKeys[key]
			if key == "isr" {
				fail("%s.isr: has no effect on a Node or Cloudflare target, which is all Docyard builds for; incremental regeneration is for Vercel and Netlify (use swr or cache instead)", path)
				continue
			}
			if !ok {
				fail("%s: unknown key %q; the keys are %s", path, key, strings.Join(sortedKeys(routeRuleKeys), ", "))
				continue
			}
			check(path+"."+key, rule[key], fail)
		}
	}
}

func checkBool(path string, v any, fail failer) {
	if _, ok := v.(bool); !ok {
		fail("%s: must be true or false", path)
	}
}

// isSeconds reports whether v is a whole number of seconds, 0 or more.
func isSeconds(v any) bool {
	n, ok := v.(int64)
	return ok && n >= 0
}

// checkSeconds checks swr, which is on or off, or a number of seconds.
func checkSeconds(path string, v any, fail failer) {
	if _, ok := v.(bool); ok || isSeconds(v) {
		return
	}
	fail("%s: must be true, false, or a whole number of seconds", path)
}

func checkHeaders(path string, v any, fail failer) {
	headers, ok := v.(map[string]any)
	if !ok {
		fail("%s: must be a table of header names to strings", path)
		return
	}
	for _, name := range sortedKeys(headers) {
		if _, ok := headers[name].(string); !ok {
			fail("%s.%q: must be a string", path, name)
		}
	}
}

// redirectKeys are the options of a redirect rule written as a table.
var redirectKeys = map[string]bool{"to": true, "statusCode": true}

func checkRedirect(path string, v any, fail failer) {
	switch r := v.(type) {
	case string:
	case map[string]any:
		for _, key := range sortedKeys(r) {
			if !redirectKeys[key] {
				fail("%s: unknown key %q; the keys are %s", path, key, strings.Join(sortedKeys(redirectKeys), ", "))
			}
		}
		if _, ok := r["to"].(string); !ok {
			fail("%s.to: required, a string", path)
		}
		if code, ok := r["statusCode"]; ok {
			if n, isInt := code.(int64); !isInt || n < 300 || n > 399 {
				fail("%s.statusCode: must be an integer from 300 to 399", path)
			}
		}
	default:
		fail("%s: must be a string or a table with to and statusCode", path)
	}
}

// cacheKeys are the options of a cache rule, with the check of each value.
var cacheKeys = map[string]func(path string, v any, fail failer){
	"maxAge": func(path string, v any, fail failer) {
		if !isSeconds(v) {
			fail("%s: must be a whole number of seconds, 0 or more", path)
		}
	},
	"staleMaxAge": func(path string, v any, fail failer) {
		if n, ok := v.(int64); !ok || n < -1 {
			fail("%s: must be a whole number of seconds, or -1 for no limit", path)
		}
	},
	"swr":         checkBool,
	"headersOnly": checkBool,
	"base":        checkString,
	"name":        checkString,
	"group":       checkString,
	"varies": func(path string, v any, fail failer) {
		list, ok := v.([]any)
		if !ok || slices.ContainsFunc(list, func(e any) bool { _, isString := e.(string); return !isString }) {
			fail("%s: must be a list of strings", path)
		}
	},
}

func checkString(path string, v any, fail failer) {
	if _, ok := v.(string); !ok {
		fail("%s: must be a string", path)
	}
}

func checkCache(path string, v any, fail failer) {
	switch c := v.(type) {
	case bool:
		if c {
			fail("%s: must be false or a table; enable caching with maxAge", path)
		}
	case map[string]any:
		for _, key := range sortedKeys(c) {
			check, ok := cacheKeys[key]
			if !ok {
				fail("%s: unknown key %q; the keys are %s", path, key, strings.Join(sortedKeys(cacheKeys), ", "))
				continue
			}
			check(path+"."+key, c[key], fail)
		}
	default:
		fail("%s: must be false or a table", path)
	}
}
