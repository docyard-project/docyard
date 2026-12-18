// The server template that modules/module.ts registers: the index address of
// each API version, relative to the base path and ending in "/".
declare module "#docyard/sitemap-directories.mjs" {
  const directories: string[];
  export default directories;
}
