import type { ContentNavigationItem } from "@nuxt/content";
import { withoutLegalSection } from "../utils/legalNav";
import {
  adoptSelfChildIcon,
  adoptSharedChildIcon,
  withDefaultNavIcon,
} from "../utils/navIcon";

/**
 * The injected nav tree plus header.extraLinks appended as flat, page-free
 * entries -- destinations outside the content collection (a blog listing
 * page excluded from queryCollectionNavigation, a changelog, ...) that the
 * generated tree has no way to represent on its own. Shared by the header's
 * menus (desktop + mobile) and the docs sidebar so all three stay in sync.
 *
 * The legal pages are left out: the footer links them (see withoutLegalSection).
 *
 * Also resolves icons on every item (including extraLinks and nested
 * children): a top-level section adopts its self-child's icon if it has
 * none of its own (see adoptSelfChildIcon), a page-less group adopts the
 * icon all of its children share (see adoptSharedChildIcon), then
 * header.defaultIcon fills in whatever's still missing. A page's own icon
 * otherwise comes through automatically via queryCollectionNavigation
 * surfacing frontmatter `navigation.icon`.
 */
export function useExtendedNavigation(
  navigation: Ref<ContentNavigationItem[]> | undefined,
) {
  const { header } = useAppConfig();
  return computed<ContentNavigationItem[]>(() =>
    withDefaultNavIcon(
      adoptSharedChildIcon(
        adoptSelfChildIcon([
          ...withoutLegalSection(navigation?.value ?? []),
          ...(header?.extraLinks ?? []).map((link) => ({
            title: link.label ?? "",
            path: link.to ?? "",
            icon: link.icon,
          })),
        ]),
      ),
      header?.defaultIcon || "i-lucide-file",
    ),
  );
}
