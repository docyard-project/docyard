<script setup lang="ts">
import type { ApiView } from "../types/docyard-api";
import type { PageBlock } from "../utils/apiSections";

// The body of an item's page: what the header does not show. Deprecation,
// declaration, relations, description, and then the headed parts.
defineProps<{
  view: ApiView;
  blocks: PageBlock[];
}>();
</script>

<template>
  <div v-if="view.item" class="api-item">
    <ApiDeprecation
      v-if="view.item.deprecated"
      :deprecation="view.item.deprecated"
    />

    <p v-if="view.item.aliasOf" class="api-item-note">
      Defined in <ApiItemLink :id="view.item.aliasOf" />.
    </p>
    <p v-else-if="view.item.inheritedFrom" class="api-item-note">
      Inherited from <ApiItemLink :id="view.item.inheritedFrom" />.
    </p>

    <ApiSignature
      v-if="view.item.signature"
      :signature="view.item.signature"
      :refs="view.item.refs"
    />

    <ApiDecorators
      v-if="view.item.decorators?.length"
      :decorators="view.item.decorators"
    />
    <ApiBases
      v-if="view.item.bases?.length"
      :bases="view.item.bases"
      :refs="view.item.refs"
    />

    <ApiMarkdown v-if="view.item.description" :text="view.item.description" />

    <ApiBlocks :subject="view.item" :blocks="blocks" :view="view" />
  </div>
</template>

<style scoped>
.api-item-note {
  margin: 0.5rem 0;
  color: var(--ui-text-muted);
  font-size: 0.95rem;
}
</style>
