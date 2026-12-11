<script setup lang="ts">
import type { DocyardRef, DocyardTypeParam } from "../types/docyard-api";

// Generic parameters: name, bound, default, and what they stand for.
const props = defineProps<{
  params: DocyardTypeParam[];
  refs?: DocyardRef[];
  label: string;
}>();

// Columns nobody filled in are left out: a bare `T` has neither.
const hasConstraint = computed(() =>
  props.params.some((p) => !!p.bound || p.default !== undefined),
);
const hasDoc = computed(() => props.params.some((p) => !!p.doc));
</script>

<template>
  <div
    class="api-scroll not-prose"
    role="region"
    tabindex="0"
    :aria-label="label"
  >
    <table class="api-grid">
      <thead>
        <tr>
          <th scope="col">Name</th>
          <th v-if="hasConstraint" scope="col">Constraint</th>
          <th v-if="hasDoc" scope="col">Description</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in params" :key="p.name">
          <th scope="row" class="api-grid-name" data-label="Name">
            <code>{{ p.name }}</code>
            <span v-if="p.kind && p.kind !== 'type'" class="api-grid-badges">
              <ApiBadge :label="p.kind" tone="muted" />
            </span>
          </th>
          <td v-if="hasConstraint" data-label="Constraint">
            <ApiTypeText v-if="p.bound" :text="p.bound" :refs="refs" />
            <span v-if="p.default !== undefined" class="api-grid-default">
              = <code>{{ p.default }}</code>
            </span>
          </td>
          <td v-if="hasDoc" data-label="Description">
            <ApiMarkdown v-if="p.doc" :text="p.doc" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
