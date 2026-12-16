/** The layouts of the landing hero. Every one aligns its text with the page
 * content: `standard` is a single column, `featured` adds a figure column,
 * `minimal` is a compact column, and `search` adds a large search field.
 * `none` shows no hero, so the page body, a site component for instance,
 * opens the page. */
export const HERO_VARIANTS = [
  "standard",
  "featured",
  "minimal",
  "search",
  "none",
] as const;

export type HeroVariant = (typeof HERO_VARIANTS)[number];

/**
 * The hero layout `hero.variant` names, `standard` when it names none.
 * Any other value fails the page, so a build stops on it instead of showing
 * a layout the author did not choose.
 */
export function resolveHeroVariant(value: string | undefined): HeroVariant {
  if (value === undefined || value === "") return "standard";
  if ((HERO_VARIANTS as readonly string[]).includes(value)) {
    return value as HeroVariant;
  }
  if (value === "centered") {
    throw new Error(
      'hero.variant "centered" was removed; use "standard", which aligns the hero with the page content',
    );
  }
  throw new Error(
    `hero.variant "${value}" is not a hero layout; use one of ${HERO_VARIANTS.join(
      ", ",
    )}`,
  );
}
