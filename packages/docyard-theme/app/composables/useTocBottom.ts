import type { PageBottomLink } from "./usePageToc";
import { resolveBottomPlacement } from "../utils/tocPlacement";

/** Injection key: the docs layout provides a ComputedRef<boolean> that is
 * true when its sidebar renders and lists the current page, so the page's
 * headings have a place there. */
export const SIDEBAR_LISTS_PAGE = "dy-sidebar-lists-page";

/** Whether pages show the right-hand "On this page" rail. True for
 * toc.placement "rail" (the default), and also for "sidebar" when no
 * sidebar lists the current page (a single-page section, a page outside
 * the navigation tree), so the headings never disappear entirely. */
export function useTocRail(): ComputedRef<boolean> {
  const appConfig = useAppConfig();
  const sidebarListsPage = inject<Ref<boolean> | undefined>(
    SIDEBAR_LISTS_PAGE,
    undefined,
  );
  return computed(
    () => appConfig.toc?.placement !== "sidebar" || !sidebarListsPage?.value,
  );
}

/** Where the edit link and extra links render on the calling page (see
 * resolveBottomPlacement). `pageHasBreadcrumbs` is false on pages that never
 * show a breadcrumb row. */
export function useTocBottomPlacement(pageHasBreadcrumbs = true) {
  const appConfig = useAppConfig();
  const rail = useTocRail();
  return computed(() =>
    resolveBottomPlacement({
      bottomPlacement: appConfig.toc?.bottom?.placement,
      tocPlacement: rail.value ? "rail" : "sidebar",
      breadcrumbs: appConfig.docyard?.breadcrumbs,
      pageHasBreadcrumbs,
    }),
  );
}

/** The edit link (when toc.bottom.edit is set) followed by
 * toc.bottom.links, for a content page. */
export function useTocBottomLinks(
  page: Ref<{ stem?: string; extension?: string } | null | undefined>,
): ComputedRef<PageBottomLink[]> {
  const appConfig = useAppConfig();
  return computed(() => {
    const bottom = appConfig.toc?.bottom;
    const out: PageBottomLink[] = [];
    if (bottom?.edit && page.value) {
      out.push({
        icon: "i-lucide-external-link",
        label: "Edit this page",
        to: `${bottom.edit}/${page.value.stem}.${page.value.extension}`,
        target: "_blank",
      });
    }
    return [...out, ...((bottom?.links ?? []) as PageBottomLink[])].filter(
      (link) => Boolean(link?.label),
    );
  });
}
