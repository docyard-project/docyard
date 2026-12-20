// A member of a family replaces its menu of sites and its bar links with
// those of the root's /sites.json once the page has hydrated, so a site
// added to the root shows on the members without a member deploy. The
// command writes docyard.family.sitesJson and docyard.family.refresh only on
// a member that is not a design preview. The work, and what keeps the
// built values, is in refreshFamily (app/utils/familySites.ts).
import { applyHeader, refreshFamily } from "../utils/familySites";

export default defineNuxtPlugin(() => {
  const appConfig = useAppConfig();

  // Once hydration has finished, not at app:mounted: the page's async parts
  // still hydrate then, and a stored copy applied that early makes them
  // differ from the built HTML (a hydration mismatch).
  onNuxtReady(() => {
    const family = appConfig.docyard?.family;
    let storage: Storage | null = null;
    try {
      storage = window.localStorage;
    } catch {
      // Site data blocked: no stored copy, the fetch still applies.
    }
    // A plain copy of the built lists, put back if a definite answer clears
    // a stored copy already shown.
    const built = JSON.parse(
      JSON.stringify({
        links: appConfig.header?.network?.links,
        sites: appConfig.header?.sites ?? undefined,
      }),
    );
    void refreshFamily({
      sitesJson: family?.sitesJson,
      refresh: family?.refresh,
      page: window.location.href,
      storage,
      fetch: (address, init) => window.fetch(address, init),
      apply: (header) => applyHeader(appConfig.header, header),
      built,
      debug: (message) => console.debug(message),
    });
  });
});
