// Lets a build wait for its icons. A page is rendered with the CSS of the
// icons on it, which the icon module requests from the build's own server.
// It gives up after a second and a half, and the first request for a
// collection reads the whole collection, so a busy build wrote pages without
// their icons; the reader's browser then fetched them from a public service.
//
// Naming every collection as a custom one makes the module ask that server
// directly, without the time limits of its request queue. Runs before the
// module's own plugin, which reads these options. Only while prerendering: a
// live server must not keep a reader waiting for an icon.
const TIMEOUT_MS = 120_000;

export default defineNuxtPlugin({
  name: "docyard:icons",
  enforce: "pre",
  setup() {
    if (!import.meta.prerender) return;
    const icon = useAppConfig().icon as {
      collections?: string[];
      customCollections?: string[];
      fetchTimeout?: number;
    };
    // A site's own collections stay listed even if `collections` omits them.
    icon.customCollections = [
      ...new Set([
        ...(icon.customCollections ?? []),
        ...(icon.collections ?? []),
      ]),
    ];
    icon.fetchTimeout = TIMEOUT_MS;
  },
});
