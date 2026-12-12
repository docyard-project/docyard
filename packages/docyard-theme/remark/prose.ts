import { transformAlerts, transformCallouts } from "./callout";
import { transformTables } from "./table";
import { transformEquations } from "./equation";

/**
 * The text rewrites that every Markdown, Quarto, and notebook page goes
 * through before Nuxt Content parses it: alert blockquotes and Quarto
 * callouts become callout components, then tables and equations follow.
 * Markdoc pages have typed tags of their own and skip these.
 */
export function transformProse(markdown: string): string {
  return transformEquations(
    transformTables(transformCallouts(transformAlerts(markdown))),
  );
}
