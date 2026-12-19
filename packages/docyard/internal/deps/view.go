package deps

import (
	"fmt"

	"github.com/docyard-project/docyard/packages/docyard/internal/config"
	"github.com/docyard-project/docyard/packages/docyard/internal/family"
	"github.com/docyard-project/docyard/packages/docyard/internal/lock"
	"github.com/docyard-project/docyard/packages/docyard/internal/source"
)

// FamilyView is what the project shows of its family, for docyard design
// preview, without resolving the lock: nil for a site without [family].
//
// A root's view is its own [family] table, and no lock is read.
// A member's comes from its root at the commit of the lock's family entry:
// the lock is never written, the root's ref is never resolved again, and the
// root's tree is the --source family= directory, else the one in the source
// cache, else that commit fetched into the cache.
// No other entry of the lock is read, so o.Mode, the Docyard version,
// and the API sources play no part.
// p is left as it is.
// A --source that RefuseViewSources refuses is an error.
func FamilyView(p *config.Project, o Options) (*config.FamilyView, error) {
	if err := RefuseViewSources(p, o); err != nil {
		return nil, err
	}
	fam := p.Config.Family
	switch {
	case fam.IsRoot():
		return family.Own(p.Config), nil
	case !fam.IsMember():
		return nil, nil
	}

	t := newTarget(p, o)
	f, err := t.read()
	if err != nil {
		return nil, t.unreadable(err)
	}
	if f == nil {
		return nil, fmt.Errorf("%s is missing; run docyard lock", t.name)
	}
	w := lock.Want{Src: fam.Root}
	// With only the family wanted, every other entry reads as no longer used.
	for _, pr := range f.Problems(map[string]lock.Want{"family": w}) {
		if pr.Key == "family" {
			return nil, fmt.Errorf("%s: family is out of date (%s); run docyard lock", t.name, pr.Reason)
		}
	}

	key := gitKeys["family"]
	spec, err := source.Parse(w.Src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	e := f.Sources["family"]
	top, err := newResolver(t, o, false).tree("family", spec, e)
	if err != nil {
		return nil, err
	}
	dir := o.Sources["family"]
	root, err := family.ReadRoot(top, spec.Sub)
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", key, where("family", e, dir), err)
	}
	// Inherit changes the project it is given; it gets a copy.
	c := *p.Config
	q := *p
	q.Config = &c
	if _, err := family.Inherit(&q, root); err != nil {
		return nil, fmt.Errorf("%s: %s: %w", key, where("family", e, dir), err)
	}
	return q.Family, nil
}

// RefuseViewSources fails on a --source directory that has no tree to
// replace in FamilyView: a design, since design preview shows the design it
// is given, and a family on a site that names no root, or with no project
// (p nil). These are errors in the command line, as in build and dev,
// whereas a view that cannot be had is the preview's warning.
func RefuseViewSources(p *config.Project, o Options) error {
	if _, ok := o.Sources["design"]; ok {
		return fmt.Errorf("--source design: design preview shows the design it is given, not site.design, so there is no tree to replace")
	}
	if _, ok := o.Sources["family"]; ok {
		if p == nil {
			return fmt.Errorf("--source family: no %s was found, so there is no tree to replace", config.Filenames[0])
		}
		if !p.Config.Family.IsMember() {
			return fmt.Errorf("--source family: the site names no family.root, so there is no tree to replace")
		}
	}
	return nil
}
