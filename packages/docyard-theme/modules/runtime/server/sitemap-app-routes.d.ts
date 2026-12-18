// The server template that modules/sitemap.ts registers: the page routes of
// the app that a static build prerenders (see pageRoutes).
declare module "#docyard/sitemap-app-routes.mjs" {
  const routes: string[];
  export default routes;
}
