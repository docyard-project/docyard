// Package diff computes breaking-change and compatibility diffs between two
// docs.json snapshots produced by docyard extract.
package diff

import (
	"fmt"
	"sort"
	"strings"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// ChangeKind classifies the nature of a change between two API versions.
type ChangeKind string

const (
	KindAdded      ChangeKind = "added"
	KindRemoved    ChangeKind = "removed"    // always breaking
	KindBreaking   ChangeKind = "breaking"   // signature / param / return type change
	KindDeprecated ChangeKind = "deprecated" // newly deprecated; not breaking on its own
	KindChanged    ChangeKind = "changed"    // non-breaking doc / example change
)

// Change describes a single difference between two versions of a documented item.
type Change struct {
	Kind   ChangeKind `json:"kind"`
	ID     string     `json:"id"`
	Path   string     `json:"path"`
	Detail string     `json:"detail"`
}

// IsBreaking reports whether c represents a change that breaks existing callers.
func (c Change) IsBreaking() bool {
	return c.Kind == KindRemoved || c.Kind == KindBreaking
}

// FileSummary is a lightweight header included in JSON output.
type FileSummary struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Version  string `json:"version,omitempty"`
	Items    int    `json:"items"`
}

// Result holds the complete diff between two docs files.
type Result struct {
	Before  FileSummary `json:"before"`
	After   FileSummary `json:"after"`
	Changes []Change    `json:"changes"`
}

// HasBreaking reports whether the result contains at least one breaking change.
func (r *Result) HasBreaking() bool {
	for _, c := range r.Changes {
		if c.IsBreaking() {
			return true
		}
	}
	return false
}

// Files computes the diff between two schema.File values.
// Changes are returned in a stable order: removals, breaking, deprecated,
// additions, then non-breaking changes — each group sorted by path.
func Files(before, after schema.File) Result {
	result := Result{
		Before: FileSummary{
			Name:     before.Name,
			Language: before.Language,
			Version:  before.Version,
			Items:    len(before.Items),
		},
		After: FileSummary{
			Name:     after.Name,
			Language: after.Language,
			Version:  after.Version,
			Items:    len(after.Items),
		},
	}

	sep := pathSeparator(after.Language)
	beforeMap := indexItems(before.Items)
	afterMap := indexItems(after.Items)

	for id, item := range beforeMap {
		if _, exists := afterMap[id]; !exists {
			result.Changes = append(result.Changes, Change{
				Kind:   KindRemoved,
				ID:     id,
				Path:   joinPath(sep, item.Path),
				Detail: fmt.Sprintf("%s removed", item.Kind),
			})
		}
	}

	for id, item := range afterMap {
		if _, exists := beforeMap[id]; !exists {
			result.Changes = append(result.Changes, Change{
				Kind:   KindAdded,
				ID:     id,
				Path:   joinPath(sep, item.Path),
				Detail: fmt.Sprintf("new %s", item.Kind),
			})
		}
	}

	for id, b := range beforeMap {
		a, exists := afterMap[id]
		if !exists {
			continue
		}
		result.Changes = append(result.Changes, compareItems(id, sep, b, a)...)
	}

	sortChanges(result.Changes)
	return result
}

func indexItems(items []schema.Item) map[string]*schema.Item {
	m := make(map[string]*schema.Item, len(items))
	for i := range items {
		m[items[i].ID] = &items[i]
	}
	return m
}

// pathSeparator is the separator readers of a language expect in a qualified
// name; it is display only, ids always use ".".
func pathSeparator(language string) string {
	if language == schema.LangRust {
		return "::"
	}
	return "."
}

func joinPath(sep string, path []string) string {
	return strings.Join(path, sep)
}

// kindPriority assigns a display order to change kinds.
func kindPriority(k ChangeKind) int {
	switch k {
	case KindRemoved:
		return 0
	case KindBreaking:
		return 1
	case KindDeprecated:
		return 2
	case KindAdded:
		return 3
	default:
		return 4
	}
}

func sortChanges(changes []Change) {
	sort.Slice(changes, func(i, j int) bool {
		pi, pj := kindPriority(changes[i].Kind), kindPriority(changes[j].Kind)
		if pi != pj {
			return pi < pj
		}
		if changes[i].Path != changes[j].Path {
			return changes[i].Path < changes[j].Path
		}
		if changes[i].Detail != changes[j].Detail {
			return changes[i].Detail < changes[j].Detail
		}
		return changes[i].ID < changes[j].ID
	})
}

func compareItems(id, sep string, before, after *schema.Item) []Change {
	var changes []Change
	path := joinPath(sep, after.Path)

	if before.Kind != after.Kind {
		changes = append(changes, Change{
			Kind:   KindBreaking,
			ID:     id,
			Path:   path,
			Detail: fmt.Sprintf("kind changed: %s → %s", before.Kind, after.Kind),
		})
		return changes
	}

	if beforePath := joinPath(sep, before.Path); beforePath != path {
		changes = append(changes, Change{
			Kind:   KindBreaking,
			ID:     id,
			Path:   path,
			Detail: fmt.Sprintf("path changed: %s → %s", beforePath, path),
		})
		return changes
	}

	if before.Deprecated == nil && after.Deprecated != nil {
		changes = append(changes, Change{
			Kind:   KindDeprecated,
			ID:     id,
			Path:   path,
			Detail: fmt.Sprintf("%s is now deprecated", after.Kind),
		})
	}

	// A removed supertype takes its members away from the item's users.
	for _, b := range before.Bases {
		if !hasBase(after.Bases, b) {
			changes = append(changes, Change{
				Kind:   KindBreaking,
				ID:     id,
				Path:   path,
				Detail: fmt.Sprintf("base %q removed", b.Text),
			})
		}
	}

	// Callables are compared by their parameters and return type. A nil Params
	// or Returns means the item has none. An item with neither on both sides
	// (a field, a constant, a type alias) has the signature as its only
	// description, so that is compared instead.
	structured := before.Params != nil || before.Returns != nil || after.Params != nil || after.Returns != nil
	if structured {
		for _, detail := range diffParams(before.Params, after.Params) {
			changes = append(changes, Change{
				Kind:   KindBreaking,
				ID:     id,
				Path:   path,
				Detail: detail,
			})
		}
		if bt, at, changed := returnTypeDiff(before.Returns, after.Returns); changed && bt != "" {
			changes = append(changes, Change{
				Kind:   KindBreaking,
				ID:     id,
				Path:   path,
				Detail: fmt.Sprintf("return type changed: %q → %q", bt, at),
			})
		}
	} else if before.Signature != "" && after.Signature != "" && before.Signature != after.Signature {
		changes = append(changes, Change{
			Kind:   KindBreaking,
			ID:     id,
			Path:   path,
			Detail: fmt.Sprintf("signature changed\n  before: %s\n  after:  %s", before.Signature, after.Signature),
		})
	}

	return changes
}

func hasBase(bases []schema.Base, b schema.Base) bool {
	for _, c := range bases {
		if c.Text == b.Text && c.Relation == b.Relation {
			return true
		}
	}
	return false
}

// isPositional reports whether callers can pass the parameter by position.
func isPositional(p schema.Param) bool {
	return p.Kind == "positional" || p.Kind == "positional-only" || p.Kind == ""
}

func diffParams(before, after []schema.Param) []string {
	var issues []string

	beforeMap := make(map[string]schema.Param, len(before))
	for _, p := range before {
		beforeMap[p.Name] = p
	}
	afterMap := make(map[string]schema.Param, len(after))
	for _, p := range after {
		afterMap[p.Name] = p
	}

	// Removed non-variadic params are always breaking — callers that passed
	// them positionally or by name will get an error.
	for name, p := range beforeMap {
		if _, exists := afterMap[name]; !exists && !isVariadic(p) {
			issues = append(issues, fmt.Sprintf("parameter %q removed", name))
		}
	}

	// Added required params (not optional, non-variadic) are breaking: existing
	// callers do not supply them.
	for name, p := range afterMap {
		if _, exists := beforeMap[name]; !exists && !p.Optional && p.Default == "" && !isVariadic(p) {
			issues = append(issues, fmt.Sprintf("parameter %q added without default", name))
		}
	}

	// Type and kind changes on surviving params (including newly typed: "" → "int").
	for name, bp := range beforeMap {
		ap, exists := afterMap[name]
		if !exists {
			continue
		}
		// Narrowing (adding or changing a type) is breaking; widening (removing
		// a type annotation) is backward-compatible and not flagged.
		if bp.Type != ap.Type && ap.Type != "" {
			issues = append(issues, fmt.Sprintf("parameter %q type changed: %q → %q", name, bp.Type, ap.Type))
		}
		bpKind := bp.Kind
		if bpKind == "" {
			bpKind = "positional"
		}
		apKind := ap.Kind
		if apKind == "" {
			apKind = "positional"
		}
		// Making a positional-only parameter positional only widens the call.
		widened := bpKind == "positional-only" && apKind == "positional"
		if bpKind != apKind && !widened {
			issues = append(issues, fmt.Sprintf("parameter %q kind changed: %q → %q", name, bpKind, apKind))
		}
		if (bp.Optional || bp.Default != "") && !ap.Optional && ap.Default == "" {
			issues = append(issues, fmt.Sprintf("parameter %q default value removed (now required)", name))
		}
	}

	// Positional parameter index changes are breaking for positional callers.
	// Tracks absolute indices so that inserting a param in the middle of a
	// positional list is caught even when surviving params keep the same
	// relative order. Keyword-only params are excluded (callers use names).
	var beforePos, afterPos []string
	for _, p := range before {
		if isPositional(p) {
			beforePos = append(beforePos, p.Name)
		}
	}
	for _, p := range after {
		if isPositional(p) {
			afterPos = append(afterPos, p.Name)
		}
	}
	beforePosIdx := make(map[string]int, len(beforePos))
	for i, name := range beforePos {
		beforePosIdx[name] = i
	}
	afterPosIdx := make(map[string]int, len(afterPos))
	for i, name := range afterPos {
		afterPosIdx[name] = i
	}
	for name, bIdx := range beforePosIdx {
		if aIdx, exists := afterPosIdx[name]; exists && bIdx != aIdx {
			issues = append(issues, fmt.Sprintf("positional parameter %q index changed from %d to %d", name, bIdx, aIdx))
		}
	}

	// Sort for deterministic output.
	sort.Strings(issues)
	return issues
}

// isVariadic reports whether a parameter is a catch-all (*args / **kwargs style)
// whose removal is unlikely to break existing callers.
func isVariadic(p schema.Param) bool {
	return p.Kind == "var-positional" || p.Kind == "var-keyword"
}

// returnTypeDiff returns the before/after type strings and whether the return
// type actually changed. nil and a Returns with an empty Type are treated as
// equivalent to avoid false positives when only doc text is added.
func returnTypeDiff(before, after *schema.Returns) (beforeType, afterType string, changed bool) {
	if before != nil {
		beforeType = before.Type
	}
	if after != nil {
		afterType = after.Type
	}
	return beforeType, afterType, beforeType != afterType
}
