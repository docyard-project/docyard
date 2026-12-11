<script setup lang="ts">
import type { ApiView } from "../types/docyard-api";
import type { PageBlock } from "../utils/apiSections";

// The body of an API's index page: the root's description and examples, then
// its members and the modules below them, so every item can be reached by
// links from here.
defineProps<{
  view: ApiView;
  blocks: PageBlock[];
}>();
</script>

<template>
  <div class="api-index">
    <ApiMarkdown v-if="view.root?.description" :text="view.root.description" />
    <ApiBlocks :subject="view.root" :blocks="blocks" :view="view" />
  </div>
</template>
