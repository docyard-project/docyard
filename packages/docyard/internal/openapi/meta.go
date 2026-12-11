package openapi

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/docyard-project/docyard/packages/docyard/internal/schema"
)

// servers lists the servers object of the file (or, with an operation or path
// item, its override). A server URL template is filled with the default of
// each variable so that it is a callable base URL; the allowed values go in the
// description.
func (d *doc) serversOf(n *yaml.Node) []schema.Server {
	var out []schema.Server
	for _, s := range seq(get(n, "servers")) {
		u := field(s, "url")
		if u == "" {
			continue
		}
		desc := []string{schema.CleanMarkdown(field(s, "description"))}
		for _, v := range pairs(get(s, "variables")) {
			def := field(v.value, "default")
			u = strings.ReplaceAll(u, "{"+v.key+"}", def)
			if allowed := strList(get(v.value, "enum")); len(allowed) > 1 {
				var shown []string
				for _, a := range allowed {
					item := "`" + a + "`"
					if a == def {
						item += " (default)"
					}
					shown = append(shown, item)
				}
				note := fmt.Sprintf("`%s` is one of %s.", v.key, strings.Join(shown, ", "))
				if vd := schema.CleanInline(field(v.value, "description")); vd != "" {
					note = strings.TrimSuffix(vd, ".") + ". " + note
				}
				desc = append(desc, note)
			}
		}
		out = append(out, schema.Server{URL: u, Description: joinParagraphs(desc...)})
	}
	return out
}

// securitySchemes lists components.securitySchemes in source order and records
// their names for the operations' security requirements.
func (d *doc) securitySchemes() []schema.SecurityScheme {
	d.securityNames = map[string]bool{}
	var out []schema.SecurityScheme
	for _, p := range pairs(get(get(d.root, "components"), "securitySchemes")) {
		s := d.follow(p.value)
		if s == nil {
			continue
		}
		ty := field(s, "type")
		if !contains(schema.SecuritySchemeTypes, ty) {
			d.warn(p.keyN, "security scheme %q has the unknown type %q; skipped", p.key, ty)
			continue
		}
		sc := schema.SecurityScheme{
			Name:        p.key,
			Type:        ty,
			Description: schema.CleanMarkdown(field(s, "description")),
		}
		switch ty {
		case "apiKey":
			sc.In, sc.Parameter = field(s, "in"), field(s, "name")
		case "http":
			sc.Scheme, sc.BearerFormat = field(s, "scheme"), field(s, "bearerFormat")
		case "openIdConnect":
			sc.OpenIDConnectURL = field(s, "openIdConnectUrl")
		case "oauth2":
			for _, f := range pairs(get(s, "flows")) {
				if !contains(schema.OAuthFlowTypes, f.key) {
					continue
				}
				flow := schema.OAuthFlow{
					Type:             f.key,
					AuthorizationURL: field(f.value, "authorizationUrl"),
					TokenURL:         field(f.value, "tokenUrl"),
					RefreshURL:       field(f.value, "refreshUrl"),
				}
				for _, sp := range pairs(get(f.value, "scopes")) {
					flow.Scopes = append(flow.Scopes, schema.Scope{Name: sp.key, Description: schema.CleanMarkdown(str(sp.value))})
				}
				sc.Flows = append(sc.Flows, flow)
			}
		}
		d.securityNames[p.key] = true
		out = append(out, sc)
	}
	return out
}

// aboutList renders the license, contact, and terms of service of info as a
// bullet list (Markdown), "" when info has none of them.
func aboutList(info *yaml.Node) string {
	link := func(label, url string) string {
		if url == "" {
			return label
		}
		return "[" + label + "](" + url + ")"
	}
	var lines []string
	if lic := get(info, "license"); lic != nil {
		name := schema.CleanInline(field(lic, "name"))
		if name == "" {
			name = field(lic, "identifier")
		}
		u := field(lic, "url")
		if u == "" && field(lic, "identifier") != "" {
			u = "https://spdx.org/licenses/" + field(lic, "identifier") + ".html"
		}
		if name != "" {
			lines = append(lines, "- **License:** "+link(name, u))
		}
	}
	if c := get(info, "contact"); c != nil {
		var parts []string
		name := schema.CleanInline(field(c, "name"))
		if u := field(c, "url"); u != "" {
			parts = append(parts, link(orString(name, "Website"), u))
		} else if name != "" {
			parts = append(parts, name)
		}
		if e := field(c, "email"); e != "" {
			parts = append(parts, link(e, "mailto:"+e))
		}
		if len(parts) > 0 {
			lines = append(lines, "- **Contact:** "+strings.Join(parts, ", "))
		}
	}
	if tos := field(info, "termsOfService"); tos != "" {
		lines = append(lines, "- **Terms of service:** "+link("Terms of service", tos))
	}
	return strings.Join(lines, "\n")
}

func orString(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}
