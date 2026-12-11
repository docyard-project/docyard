<script setup lang="ts">
import type { MDCRoot } from "@nuxtjs/mdc";
import { plainProse, proseKey } from "../utils/apiMarkdown";

// Renders a prose field of an API file (Markdown, see types/docyard-api.ts).
// The page parses all of its prose in one pass (see the API page) and reduces
// the result to a fixed set of tags; this component only draws that tree. A
// string the page did not parse shows as text, never as markup.
const props = defineProps<{
  text: string;
  /** One line of inline Markdown: the paragraph wrapper is dropped. */
  inline?: boolean;
}>();

const context = useApiContext();
const body = computed(
  () =>
    (context.value.prose[proseKey(props.text)] ??
      plainProse(props.text)) as MDCRoot,
);

// Components that render the parsed tree are resolved by name, so they must
// be global (see test/api-components.test.ts).
const components = { a: "ApiMdLink", pre: "ProsePre", table: "ApiMdTable" };
</script>

<template>
  <MDCRenderer
    :body="body"
    :data="{}"
    :tag="inline ? 'span' : 'div'"
    :unwrap="inline ? 'p' : false"
    :prose="false"
    :components="components"
    :class="inline ? 'api-md api-md--inline' : 'api-md'"
  />
</template>

<style scoped>
.api-md {
  min-width: 0;
  overflow-wrap: anywhere;
}
/* The prose rules of the docs column apply to a description as they do to a
 * page; the first and last blocks sit flush so a card or a cell keeps its
 * own padding. */
.api-md > :deep(:first-child) {
  margin-top: 0;
}
.api-md > :deep(:last-child) {
  margin-bottom: 0;
}
.api-md :deep(h4),
.api-md :deep(h5),
.api-md :deep(h6) {
  font-size: 1rem;
  margin-top: 1.25rem;
  margin-bottom: 0.4rem;
}
.api-md :deep(.docyard-code-block) {
  margin-block: 0.9rem;
}
</style>
