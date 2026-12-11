import type { TocLink } from "@nuxt/content";
import { useScrollspy } from "#ui/composables/useScrollspy";
import { flattenTocIds, pickCurrentHeading } from "../utils/tocCurrent";

/** An edit link or extra link shown next to the page's table of contents. */
export type PageBottomLink = {
  label: string;
  to: string;
  icon?: string;
  target?: string;
};

type PageTocState = {
  path: string;
  links: TocLink[];
  bottomLinks: PageBottomLink[];
  /** Headings in view (as the rail's highlight shows them). */
  active: string[];
  /** The one heading marked current (see pickCurrentHeading). */
  current: string | null;
};

const EMPTY: PageTocState = {
  path: "",
  links: [],
  bottomLinks: [],
  active: [],
  current: null,
};

function pageTocState() {
  return useState<PageTocState>("dy-page-toc", () => ({ ...EMPTY }));
}

/** The shared state, or EMPTY when it belongs to another route. */
function useCurrentPageState() {
  const state = pageTocState();
  const route = useRoute();
  return computed(() =>
    state.value.path === route.path ? state.value : EMPTY,
  );
}

/**
 * The current page's heading links (same shape as `page.body.toc.links`),
 * for the sidebar, which lists them under the active page when
 * `toc.placement` is "sidebar". Empty when the current page publishes none.
 *
 * Pages publish on the client only (after mount): the layout's sidebar is
 * rendered on the server before the page's own setup runs, so a value set
 * during server rendering would make the client's first render differ from
 * the server HTML. Entries left behind by a previous page are ignored
 * because they are keyed by route path.
 */
export function usePageToc(): ComputedRef<TocLink[]> {
  const page = useCurrentPageState();
  return computed(() => page.value.links);
}

/** Ids of the current page's headings that are in view. */
export function usePageTocActive(): ComputedRef<string[]> {
  const page = useCurrentPageState();
  return computed(() => page.value.active);
}

/** Id of the one heading a table of contents marks as current (the topmost
 * heading in view, or the last one above the viewport), or null. */
export function usePageTocCurrent(): ComputedRef<string | null> {
  const page = useCurrentPageState();
  return computed(() => page.value.current);
}

/**
 * The current page's edit link and extra links, for the breadcrumb bar's
 * actions slot (toc.bottom.placement "header"). Same client-only rule as
 * usePageToc.
 */
export function usePageBottomLinks(): ComputedRef<PageBottomLink[]> {
  const page = useCurrentPageState();
  return computed(() => page.value.bottomLinks);
}

/**
 * Publishes the calling page's headings and bottom links while it is
 * mounted, and tracks which headings are in view. Called by every page that
 * can show the rail, whether or not the rail is shown, so the sidebar list
 * gets the same state.
 */
export function publishPageToc(
  links: () => TocLink[] | undefined | null,
  bottomLinks: () => PageBottomLink[] | undefined | null = () => [],
) {
  const state = pageTocState();
  const route = useRoute();
  // The route path at setup time: the page belongs to that path even while
  // the router has already moved on during a navigation.
  const path = route.path;
  const { visibleHeadings, activeHeadings, updateHeadings } = useScrollspy();
  const ids = computed(() => flattenTocIds(links() ?? []));

  const owned = () => state.value.path === path;
  const publish = () => {
    state.value = {
      path,
      links: links() ?? [],
      bottomLinks: bottomLinks() ?? [],
      active: [...activeHeadings.value],
      current: currentHeading(),
    };
  };
  function currentHeading() {
    return pickCurrentHeading(
      ids.value,
      visibleHeadings.value,
      (id) => document.getElementById(id)?.getBoundingClientRect().top,
    );
  }

  // After a client-side navigation the page can mount before its body has
  // rendered the headings, so observing retries on the next frames until
  // every heading is found (or about two seconds have passed).
  let retryFrame = 0;
  function observeHeadings(attempt = 0) {
    cancelAnimationFrame(retryFrame);
    if (!ids.value.length) return;
    const selector = ids.value.map((id) => `#${CSS.escape(id)}`).join(", ");
    const headings = Array.from(document.querySelectorAll(selector));
    updateHeadings(headings);
    if (headings.length < ids.value.length && attempt < 120) {
      retryFrame = requestAnimationFrame(() => observeHeadings(attempt + 1));
    }
  }

  const nuxtApp = useNuxtApp();
  const offLoadingEnd = nuxtApp.hooks.hook("page:loading:end", () =>
    observeHeadings(),
  );
  const offTransitionFinish = nuxtApp.hooks.hook("page:transition:finish", () =>
    observeHeadings(),
  );

  onMounted(() => {
    publish();
    observeHeadings();
    watch(
      [links, bottomLinks],
      () => {
        publish();
        nextTick(() => observeHeadings());
      },
      { deep: true },
    );
    watch([visibleHeadings, activeHeadings], () => {
      if (!owned()) return;
      state.value = {
        ...state.value,
        active: [...activeHeadings.value],
        current: currentHeading(),
      };
    });
  });
  onBeforeUnmount(() => {
    cancelAnimationFrame(retryFrame);
    offLoadingEnd();
    offTransitionFinish();
    if (owned()) state.value = { ...EMPTY };
  });
}
