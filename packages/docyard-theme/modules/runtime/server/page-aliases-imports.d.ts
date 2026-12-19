// The server template that modules/page-aliases.ts registers: the options of
// resolvePageAliases.
declare module "#docyard/page-aliases.mjs" {
  const options: { encoded: boolean; withBase: boolean };
  export default options;
}

// Nitro's public asset manifest: an entry per file of the public directory,
// keyed by its decoded path below the base path. Nitro's static handler and
// its Cloudflare entries read this object.
declare module "#nitro-internal-virtual/public-assets-data" {
  const assets: Record<string, Record<string, unknown>>;
  export default assets;
}
