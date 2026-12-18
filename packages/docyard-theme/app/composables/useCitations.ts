import type { ComputedRef, InjectionKey } from "vue";
import { bibliographyBlockPaths } from "../utils/csl";
import type { MinimarkChild } from "../utils/leadParagraph";

// Whether the page being rendered lists bibliography entries.
const LISTS_ENTRIES: InjectionKey<ComputedRef<boolean>> = Symbol(
  "docyard:lists-bibliography",
);

/**
 * Tell the citations of a page whether its body has a bibliography or full
 * bibliography block, so a citation links to `#ref-<key>` only when that
 * anchor exists. A page that renders a content body calls this before the body
 * renders: a citation comes before the block it links to, so the block cannot
 * announce itself in time.
 */
export function providePageBibliography(
  body: () => readonly MinimarkChild[] | undefined,
): void {
  provide(
    LISTS_ENTRIES,
    computed(() => bibliographyBlockPaths(body() ?? []).length > 0),
  );
}

export function useCitations() {
  const route = useRoute();
  const cited = useState<string[]>(`docyard:cite:${route.path}`, () => []);
  const listsEntries = inject(
    LISTS_ENTRIES,
    computed(() => false),
  );

  function register(keys: string[]) {
    for (const key of keys) {
      if (!cited.value.includes(key)) cited.value.push(key);
    }
  }

  return { cited, register, listsEntries };
}
