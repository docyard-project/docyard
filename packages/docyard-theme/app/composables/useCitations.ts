import type { ComputedRef, InjectionKey } from "vue";
import { bibliographyBlockPaths } from "../utils/csl";
import type { MinimarkChild } from "../utils/leadParagraph";

// The files the bibliography blocks of the page being rendered read.
const BLOCK_PATHS: InjectionKey<ComputedRef<string[]>> = Symbol(
  "docyard:bibliography-blocks",
);

/**
 * Tell the citations of a page which files its bibliography and full
 * bibliography blocks read, so a citation links to `#ref-<key>` only when a
 * block lists that entry. A page that renders a content body calls this
 * before the body renders: a citation comes before the block it links to, so
 * the block cannot announce itself in time.
 */
export function providePageBibliography(
  body: () => readonly MinimarkChild[] | undefined,
): void {
  provide(
    BLOCK_PATHS,
    computed(() => bibliographyBlockPaths(body() ?? [])),
  );
}

export function useCitations() {
  const route = useRoute();
  const cited = useState<string[]>(`docyard:cite:${route.path}`, () => []);
  const blockPaths = inject(
    BLOCK_PATHS,
    computed(() => []),
  );

  function register(keys: string[]) {
    for (const key of keys) {
      if (!cited.value.includes(key)) cited.value.push(key);
    }
  }

  return { cited, register, blockPaths };
}
