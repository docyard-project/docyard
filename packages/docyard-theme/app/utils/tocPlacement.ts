export type BottomPlacement = "rail" | "article" | "header";

/**
 * Where the edit link and extra links actually render. The configured
 * placement is kept when it can show; otherwise the links move to the
 * article footer rather than disappearing: "rail" needs the right rail
 * (absent when toc.placement is "sidebar"), and "header" needs a breadcrumb
 * row (absent when breadcrumbs are "none", or on a page that never shows
 * breadcrumbs, such as the landing page).
 */
export function resolveBottomPlacement(options: {
  bottomPlacement?: string;
  tocPlacement?: string;
  breadcrumbs?: string;
  pageHasBreadcrumbs?: boolean;
}): BottomPlacement {
  const placement = options.bottomPlacement ?? "rail";
  if (placement === "header") {
    const shown =
      (options.breadcrumbs ?? "none") !== "none" &&
      options.pageHasBreadcrumbs !== false;
    return shown ? "header" : "article";
  }
  if (placement === "article") return "article";
  return options.tocPlacement === "sidebar" ? "article" : "rail";
}
