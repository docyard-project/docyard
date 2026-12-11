<script setup lang="ts">
import type { DocyardExample } from "../types/docyard-api";
import { exampleFence, flagLabel } from "../utils/apiExamples";

// Code examples: an optional title and introduction, the code with its
// language highlighted and a copy button (prompts of a `>>>` transcript are
// left out of the copied text), and the doctest flags as small badges.
defineProps<{ examples: DocyardExample[] }>();
</script>

<template>
  <div class="api-examples">
    <figure v-for="(ex, i) in examples" :key="i" class="api-example">
      <figcaption v-if="ex.title || ex.flags?.length" class="api-example-head">
        <span v-if="ex.title" class="api-example-title">{{ ex.title }}</span>
        <span v-if="ex.flags?.length" class="api-example-flags">
          <ApiBadge
            v-for="flag in ex.flags"
            :key="flag"
            :label="flagLabel(flag)"
            tone="muted"
          />
        </span>
      </figcaption>
      <ApiMarkdown v-if="ex.text" :text="ex.text" />
      <ApiMarkdown :text="exampleFence(ex)" />
    </figure>
  </div>
</template>

<style scoped>
.api-example {
  margin: 0 0 1.25rem;
}
.api-example-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.75rem;
  margin-bottom: 0.4rem;
}
.api-example-title {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.api-example-flags {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 0.25rem;
}
</style>
