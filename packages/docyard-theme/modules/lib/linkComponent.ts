/** Whether a module id is Nuxt UI's Link.vue itself, not a block of it. */
export function isLinkComponent(id: string): boolean {
  return /\/@nuxt\/ui\/dist\/runtime\/components\/Link\.vue$/.test(
    id.replace(/\\/g, "/"),
  );
}

const SETUP = "const route = useRoute();\n";
const IMPORTS = 'from "#imports";\n';
const HREF = "href: String(to)";

/**
 * Nuxt UI's Link.vue with the base path before an internal address that has a
 * `target`. An `external` link keeps its address: it names a page outside
 * this site, such as another project on the same host.
 */
export function basePathOnTargetLinks(code: string): string {
  const parts = code.split(HREF);
  if (
    parts.length !== 3 ||
    code.split(SETUP).length !== 2 ||
    code.split(IMPORTS).length !== 2
  )
    throw new Error(
      "[docyard:links] Link.vue of @nuxt/ui has changed; update modules/lib/linkComponent.ts",
    );
  return parts
    .join("href: siteHref(String(to))")
    .replace(
      IMPORTS,
      `${IMPORTS}import { useRuntimeConfig as useSiteConfig } from "#imports";\nimport { joinURL as joinSiteURL } from "ufo";\n`,
    )
    .replace(
      SETUP,
      `${SETUP}const siteBase = useSiteConfig().app.baseURL;
const siteHref = (address) =>
  !props.external && /^\\/(?!\\/)/.test(address) ? joinSiteURL(siteBase, address) : address;
`,
    );
}
