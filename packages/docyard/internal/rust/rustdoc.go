package rust

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// SupportedFormatVersions lists the rustdoc JSON format versions the
// normalizer decodes. rustdoc JSON is unstable and each toolchain release
// emits its own version, so the decoder is written against exactly these.
// Version 62 adds the ABI of foreign statics and types, which the normalizer
// does not read, and gives a foreign static a null expression.
var SupportedFormatVersions = []int{61, 62}

// RustdocFile is the top-level structure of rustdoc JSON output.
type RustdocFile struct {
	Root           int                        `json:"root"`
	FormatVersion  int                        `json:"format_version"`
	CrateVersion   string                     `json:"crate_version"`
	Index          map[string]*rdItem         `json:"index"`
	Paths          map[string]rdPathInfo      `json:"paths"`
	ExternalCrates map[string]rdExternalCrate `json:"external_crates"`

	byID map[int]*rdItem
}

// ParseRustdoc decodes rustdoc JSON. The format version is checked before
// anything else is decoded, so a toolchain that emits another version fails
// with a message that says what to change.
func ParseRustdoc(data []byte) (*RustdocFile, error) {
	var head struct {
		FormatVersion *int `json:"format_version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("not rustdoc JSON: %w", err)
	}
	if head.FormatVersion == nil {
		return nil, fmt.Errorf("not rustdoc JSON: no format_version field")
	}
	if !slices.Contains(SupportedFormatVersions, *head.FormatVersion) {
		var want []string
		for _, v := range SupportedFormatVersions {
			want = append(want, strconv.Itoa(v))
		}
		return nil, fmt.Errorf(
			"rustdoc JSON format version %d is not supported: this docyard reads format version %s. "+
				"rustdoc JSON is unstable and every Rust release emits its own format version, "+
				"so document the crate with a toolchain that emits a supported one (`rustc --version` shows the toolchain in use)",
			*head.FormatVersion, strings.Join(want, ", "))
	}
	var doc RustdocFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("decode rustdoc JSON: %w", err)
	}
	return &doc, doc.index()
}

// index builds the integer-keyed item table and checks that the root exists.
func (d *RustdocFile) index() error {
	d.byID = make(map[int]*rdItem, len(d.Index))
	for key, it := range d.Index {
		id, err := strconv.Atoi(key)
		if err != nil {
			return fmt.Errorf("rustdoc JSON: item key %q is not an integer", key)
		}
		if it == nil {
			continue
		}
		it.ID = id
		for k := range it.Inner {
			it.kind = k
		}
		d.byID[id] = it
	}
	if d.byID[d.Root] == nil {
		return fmt.Errorf("rustdoc JSON: the root item %d is not in the index", d.Root)
	}
	return nil
}

// item returns the indexed item, nil when rustdoc left it out.
func (d *RustdocFile) item(id int) *rdItem { return d.byID[id] }

type rdExternalCrate struct {
	Name        string `json:"name"`
	HTMLRootURL string `json:"html_root_url"`
}

type rdPathInfo struct {
	CrateID int      `json:"crate_id"`
	Path    []string `json:"path"`
	Kind    string   `json:"kind"`
}

// rdItem is one entry of the rustdoc index.
type rdItem struct {
	ID          int               `json:"id"`
	CrateID     int               `json:"crate_id"`
	Name        string            `json:"name"`
	Span        *rdSpan           `json:"span"`
	Visibility  json.RawMessage   `json:"visibility"`
	Docs        string            `json:"docs"`
	Links       map[string]int    `json:"links"`
	Attrs       []json.RawMessage `json:"attrs"`
	Deprecation *rdDeprecation    `json:"deprecation"`
	Inner       rdInner           `json:"inner"`

	kind string // the single key of Inner
}

// rdInner is an item's payload by its kind. A kind without a payload is a
// plain string, such as the "extern_type" of format version 61.
type rdInner map[string]json.RawMessage

func (in *rdInner) UnmarshalJSON(b []byte) error {
	var kind string
	if json.Unmarshal(b, &kind) == nil {
		*in = rdInner{kind: json.RawMessage("null")}
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*in = m
	return nil
}

type rdSpan struct {
	Filename string `json:"filename"`
	Begin    [2]int `json:"begin"`
	End      [2]int `json:"end"`
}

type rdDeprecation struct {
	Since string `json:"since"`
	Note  string `json:"note"`
}

// isPublic reports whether the item is declared pub. Members of traits, enums,
// and impls of traits inherit their visibility and report "default".
func (it *rdItem) isPublic() bool {
	var s string
	return json.Unmarshal(it.Visibility, &s) == nil && s == "public"
}

// decode reads the item's inner payload into v.
func (it *rdItem) decode(v any) error {
	raw, ok := it.Inner[it.kind]
	if !ok {
		return fmt.Errorf("item %d (%s) has no inner payload", it.ID, it.Name)
	}
	return json.Unmarshal(raw, v)
}

// attr is a decoded attribute: a unit attribute such as "non_exhaustive"
// carries only Name, and the others carry their payload in Raw.
type attr struct {
	Name string
	Raw  json.RawMessage
}

func (it *rdItem) attributes() []attr {
	out := make([]attr, 0, len(it.Attrs))
	for _, raw := range it.Attrs {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			out = append(out, attr{Name: s})
			continue
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		for k, v := range m {
			out = append(out, attr{Name: k, Raw: v})
		}
	}
	return out
}

// hidden reports whether the item carries #[doc(hidden)].
func (it *rdItem) hidden() bool {
	for _, a := range it.attributes() {
		if a.Name == "other" {
			var s string
			if json.Unmarshal(a.Raw, &s) == nil && strings.HasPrefix(s, "#[doc(hidden)") {
				return true
			}
		}
	}
	return false
}

// Decoded inner payloads.

type rdModule struct {
	IsCrate bool  `json:"is_crate"`
	Items   []int `json:"items"`
}

type rdUse struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	ID     *int   `json:"id"`
	IsGlob bool   `json:"is_glob"`
}

type rdStruct struct {
	Kind     rdFields   `json:"kind"`
	Generics rdGenerics `json:"generics"`
	Impls    []int      `json:"impls"`
}

type rdUnion struct {
	Generics rdGenerics `json:"generics"`
	Fields   []int      `json:"fields"`
	Impls    []int      `json:"impls"`
}

type rdEnum struct {
	Generics rdGenerics `json:"generics"`
	Variants []int      `json:"variants"`
	Impls    []int      `json:"impls"`
}

type rdVariant struct {
	Kind         rdFields `json:"kind"`
	Discriminant *struct {
		Expr  string `json:"expr"`
		Value string `json:"value"`
	} `json:"discriminant"`
}

type rdTrait struct {
	IsAuto          bool       `json:"is_auto"`
	IsUnsafe        bool       `json:"is_unsafe"`
	Items           []int      `json:"items"`
	Generics        rdGenerics `json:"generics"`
	Bounds          []rdBound  `json:"bounds"`
	Implementations []int      `json:"implementations"`
}

type rdImpl struct {
	IsUnsafe    bool       `json:"is_unsafe"`
	Generics    rdGenerics `json:"generics"`
	Trait       *rdPath    `json:"trait"`
	For         rdType     `json:"for"`
	Items       []int      `json:"items"`
	IsNegative  bool       `json:"is_negative"`
	IsSynthetic bool       `json:"is_synthetic"`
	BlanketImpl *rdType    `json:"blanket_impl"`
}

type rdFunction struct {
	Sig      rdFnSig    `json:"sig"`
	Generics rdGenerics `json:"generics"`
	Header   rdHeader   `json:"header"`
	HasBody  bool       `json:"has_body"`
}

type rdTypeAlias struct {
	Type     rdType     `json:"type"`
	Generics rdGenerics `json:"generics"`
}

type rdConstant struct {
	Type  rdType  `json:"type"`
	Const rdConst `json:"const"`
}

type rdStatic struct {
	Type      rdType `json:"type"`
	IsMutable bool   `json:"is_mutable"`
	Expr      string `json:"expr"`
	IsUnsafe  bool   `json:"is_unsafe"`
}

type rdAssocConst struct {
	Type  rdType  `json:"type"`
	Value *string `json:"value"`
}

type rdAssocType struct {
	Generics rdGenerics `json:"generics"`
	Bounds   []rdBound  `json:"bounds"`
	Type     *rdType    `json:"type"`
}

type rdProcMacro struct {
	Kind string `json:"kind"`
}

// rdFields is the shape of the fields of a struct or enum variant.
type rdFields struct {
	Kind     string // "unit", "tuple", or "plain"
	Fields   []int  // ids of the public fields
	Stripped bool   // some fields are private
}

func (f *rdFields) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		// A unit struct is "unit" and a unit variant "plain": neither has fields.
		f.Kind = "unit"
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	for k, v := range m {
		switch k {
		case "tuple":
			f.Kind = "tuple"
			var ids []*int
			if err := json.Unmarshal(v, &ids); err != nil {
				return err
			}
			for _, id := range ids {
				if id == nil {
					f.Stripped = true
				} else {
					f.Fields = append(f.Fields, *id)
				}
			}
		case "plain", "struct":
			f.Kind = "plain"
			var p struct {
				Fields   []int `json:"fields"`
				Stripped bool  `json:"has_stripped_fields"`
			}
			if err := json.Unmarshal(v, &p); err != nil {
				return err
			}
			f.Fields, f.Stripped = p.Fields, p.Stripped
		default:
			return fmt.Errorf("unknown field layout %q", k)
		}
	}
	return nil
}

// Generics.

type rdGenerics struct {
	Params []rdGenericParam `json:"params"`
	Where  []rdWhere        `json:"where_predicates"`
}

type rdGenericParam struct {
	Name string `json:"name"`
	Kind struct {
		Lifetime *struct {
			Outlives []string `json:"outlives"`
		} `json:"lifetime"`
		Type *struct {
			Bounds      []rdBound `json:"bounds"`
			Default     *rdType   `json:"default"`
			IsSynthetic bool      `json:"is_synthetic"`
		} `json:"type"`
		Const *struct {
			Type    rdType  `json:"type"`
			Default *string `json:"default"`
		} `json:"const"`
	} `json:"kind"`
}

func (p rdGenericParam) synthetic() bool {
	return p.Kind.Type != nil && p.Kind.Type.IsSynthetic
}

type rdWhere struct {
	Bound *struct {
		Type          rdType           `json:"type"`
		Bounds        []rdBound        `json:"bounds"`
		GenericParams []rdGenericParam `json:"generic_params"`
	} `json:"bound_predicate"`
	Lifetime *struct {
		Lifetime string   `json:"lifetime"`
		Outlives []string `json:"outlives"`
	} `json:"lifetime_predicate"`
	Eq *struct {
		Lhs rdType `json:"lhs"`
		Rhs rdTerm `json:"rhs"`
	} `json:"eq_predicate"`
}

type rdBound struct {
	TraitBound *struct {
		Trait         rdPath           `json:"trait"`
		GenericParams []rdGenericParam `json:"generic_params"`
		Modifier      string           `json:"modifier"`
	} `json:"trait_bound"`
	Outlives *string         `json:"outlives"`
	Use      json.RawMessage `json:"use"`
}

type rdPath struct {
	Path string  `json:"path"`
	ID   *int    `json:"id"`
	Args *rdArgs `json:"args"`
}

// rdArgs holds the generic arguments of a path.
type rdArgs struct {
	Angle *struct {
		Args        []rdArg        `json:"args"`
		Constraints []rdConstraint `json:"constraints"`
	}
	Paren *struct {
		Inputs []rdType `json:"inputs"`
		Output *rdType  `json:"output"`
	}
	ReturnTypeNotation bool
}

func (a *rdArgs) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		a.ReturnTypeNotation = s == "return_type_notation"
		return nil
	}
	var m struct {
		Angle *struct {
			Args        []rdArg        `json:"args"`
			Constraints []rdConstraint `json:"constraints"`
		} `json:"angle_bracketed"`
		Paren *struct {
			Inputs []rdType `json:"inputs"`
			Output *rdType  `json:"output"`
		} `json:"parenthesized"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	a.Angle, a.Paren = m.Angle, m.Paren
	return nil
}

// rdArg is one generic argument: a lifetime, a type, a const, or "_".
type rdArg struct {
	Lifetime *string
	Type     *rdType
	Const    *rdConst
	Infer    bool
}

func (a *rdArg) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		a.Infer = s == "infer"
		return nil
	}
	var m struct {
		Lifetime *string  `json:"lifetime"`
		Type     *rdType  `json:"type"`
		Const    *rdConst `json:"const"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	a.Lifetime, a.Type, a.Const = m.Lifetime, m.Type, m.Const
	return nil
}

type rdConst struct {
	Expr  string  `json:"expr"`
	Value *string `json:"value"`
}

type rdTerm struct {
	Type     *rdType  `json:"type"`
	Constant *rdConst `json:"constant"`
}

type rdConstraint struct {
	Name    string  `json:"name"`
	Args    *rdArgs `json:"args"`
	Binding struct {
		Equality   *rdTerm   `json:"equality"`
		Constraint []rdBound `json:"constraint"`
	} `json:"binding"`
}

// rdType is a rustdoc type. Tag names the variant and the other fields hold
// its payload.
type rdType struct {
	Tag       string
	Path      *rdPath   // resolved_path
	Name      string    // generic, primitive
	Elems     []rdType  // tuple
	Elem      *rdType   // slice, array, raw_pointer, borrowed_ref, pat
	Len       string    // array
	Mutable   bool      // raw_pointer, borrowed_ref
	Lifetime  string    // borrowed_ref
	Bounds    []rdBound // impl_trait
	Dyn       *rdDyn
	Fn        *rdFnPtr
	Qualified *rdQualified
}

type rdDyn struct {
	Traits []struct {
		Trait         rdPath           `json:"trait"`
		GenericParams []rdGenericParam `json:"generic_params"`
	} `json:"traits"`
	Lifetime *string `json:"lifetime"`
}

type rdFnPtr struct {
	Sig           rdFnSig          `json:"sig"`
	GenericParams []rdGenericParam `json:"generic_params"`
	Header        rdHeader         `json:"header"`
}

type rdQualified struct {
	Name     string  `json:"name"`
	Args     *rdArgs `json:"args"`
	SelfType rdType  `json:"self_type"`
	Trait    *rdPath `json:"trait"`
}

func (t *rdType) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		t.Tag = s
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	for tag, raw := range m {
		t.Tag = tag
		switch tag {
		case "resolved_path":
			t.Path = new(rdPath)
			return json.Unmarshal(raw, t.Path)
		case "generic":
			return json.Unmarshal(raw, &t.Name)
		case "primitive":
			return json.Unmarshal(raw, &t.Name)
		case "tuple":
			return json.Unmarshal(raw, &t.Elems)
		case "slice":
			t.Elem = new(rdType)
			return json.Unmarshal(raw, t.Elem)
		case "array":
			var a struct {
				Type rdType `json:"type"`
				Len  string `json:"len"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return err
			}
			t.Elem, t.Len = &a.Type, a.Len
		case "pat":
			var a struct {
				Type rdType `json:"type"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return err
			}
			t.Elem = &a.Type
		case "impl_trait":
			return json.Unmarshal(raw, &t.Bounds)
		case "dyn_trait":
			t.Dyn = new(rdDyn)
			return json.Unmarshal(raw, t.Dyn)
		case "function_pointer":
			t.Fn = new(rdFnPtr)
			return json.Unmarshal(raw, t.Fn)
		case "raw_pointer":
			var a struct {
				Mutable bool   `json:"is_mutable"`
				Type    rdType `json:"type"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return err
			}
			t.Mutable, t.Elem = a.Mutable, &a.Type
		case "borrowed_ref":
			var a struct {
				Lifetime *string `json:"lifetime"`
				Mutable  bool    `json:"is_mutable"`
				Type     rdType  `json:"type"`
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return err
			}
			t.Mutable, t.Elem = a.Mutable, &a.Type
			if a.Lifetime != nil {
				t.Lifetime = *a.Lifetime
			}
		case "qualified_path":
			t.Qualified = new(rdQualified)
			return json.Unmarshal(raw, t.Qualified)
		default:
			return fmt.Errorf("unknown rustdoc type %q", tag)
		}
	}
	return nil
}

// Function signatures.

type rdFnSig struct {
	Inputs    []rdInput `json:"inputs"`
	Output    *rdType   `json:"output"`
	CVariadic bool      `json:"is_c_variadic"`
}

// rdInput is a [name, type] pair.
type rdInput struct {
	Name string
	Type rdType
}

func (in *rdInput) UnmarshalJSON(b []byte) error {
	var parts []json.RawMessage
	if err := json.Unmarshal(b, &parts); err != nil || len(parts) != 2 {
		return fmt.Errorf("function input is not a [name, type] pair")
	}
	if err := json.Unmarshal(parts[0], &in.Name); err != nil {
		return err
	}
	return json.Unmarshal(parts[1], &in.Type)
}

type rdHeader struct {
	IsConst  bool  `json:"is_const"`
	IsUnsafe bool  `json:"is_unsafe"`
	IsAsync  bool  `json:"is_async"`
	ABI      rdABI `json:"abi"`
}

// rdABI is the calling convention as written after extern, "" for Rust.
type rdABI string

func (a *rdABI) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		if s != "Rust" {
			*a = rdABI(strings.ToLower(s))
		}
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	for k, v := range m {
		if k == "Other" {
			var name string
			if err := json.Unmarshal(v, &name); err != nil {
				return err
			}
			*a = rdABI(name)
			return nil
		}
		name := k
		if k != "C" {
			name = strings.ToLower(k)
		}
		var u struct {
			Unwind bool `json:"unwind"`
		}
		_ = json.Unmarshal(v, &u)
		if u.Unwind {
			name += "-unwind"
		}
		*a = rdABI(name)
	}
	return nil
}
