// A site of the family, as appConfig.docyard.family.sites holds it.
export interface FamilySite {
  label: string;
  // The site's address, as the root's docyard.toml writes it.
  to: string;
  description?: string;
  icon?: string;
}

// One line of text: runs of white space, line breaks included, as one space.
function oneLine(value: string | undefined): string {
  return (value ?? "").replace(/\s+/g, " ").trim();
}

// The sites ::docyard-family-sites shows, as cards on the page and as list
// items in its Markdown, so both list the same ones: in the order the root
// lists them, each field on one line, and without a site that has no label
// or no address.
export function familyCards(
  sites: readonly FamilySite[] | undefined,
): FamilySite[] {
  return (sites ?? []).flatMap((site) => {
    const label = oneLine(site.label);
    const to = oneLine(site.to);
    if (!label || !to) return [];
    const card: FamilySite = { label, to };
    const description = oneLine(site.description);
    if (description) card.description = description;
    if (site.icon) card.icon = site.icon;
    return [card];
  });
}
