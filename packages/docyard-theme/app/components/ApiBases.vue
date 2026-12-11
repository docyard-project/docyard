<script setup lang="ts">
import type { DocyardBase, DocyardRef } from "../types/docyard-api";

// What a type extends and implements, each name linked where it resolves.
defineProps<{
  bases: DocyardBase[];
  refs?: DocyardRef[];
}>();

const labels = { extends: "Extends", implements: "Implements" } as const;
</script>

<template>
  <dl class="api-bases">
    <template
      v-for="relation in ['extends', 'implements'] as const"
      :key="relation"
    >
      <template v-if="bases.some((b) => b.relation === relation)">
        <dt>{{ labels[relation] }}</dt>
        <dd>
          <template
            v-for="(b, i) in bases.filter((x) => x.relation === relation)"
            :key="b.text"
          >
            <template v-if="i > 0">, </template>
            <ApiTypeText
              :text="b.text"
              :refs="
                b.id ? [{ text: b.text, id: b.id }, ...(refs ?? [])] : refs
              "
            />
          </template>
        </dd>
      </template>
    </template>
  </dl>
</template>

<style scoped>
.api-bases {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 0.25rem 1rem;
  margin: 0.75rem 0;
  font-size: 0.95rem;
}
.api-bases dt {
  color: var(--ui-text-muted);
}
.api-bases dd {
  margin: 0;
  overflow-wrap: anywhere;
}
</style>
