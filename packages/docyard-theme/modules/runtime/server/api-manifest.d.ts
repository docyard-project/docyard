// The server template that modules/module.ts registers: what the theme knows
// of the extracted APIs without reading their files (see ApiManifest).
declare module "#docyard/api-manifest.mjs" {
  const manifest: import("../../../app/utils/apiFile").ApiManifest;
  export default manifest;
}
