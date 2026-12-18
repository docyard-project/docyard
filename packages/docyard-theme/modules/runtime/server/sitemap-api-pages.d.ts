// The server template that modules/module.ts registers: every page path of
// the current site's APIs, in the escaped form the API links use.
declare module "#docyard/sitemap-api-pages.mjs" {
  const pages: string[];
  export default pages;
}
