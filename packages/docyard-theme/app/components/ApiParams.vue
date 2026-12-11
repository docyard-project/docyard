<script setup lang="ts">
import type { DocyardParam, DocyardRef } from "../types/docyard-api";
import { paramBadges, paramName } from "../utils/apiParams";

// The parameters of a callable, the props of a component, or the parameters
// of an operation. A table on wide screens and stacked rows on narrow ones.
const props = defineProps<{
  params: DocyardParam[];
  refs?: DocyardRef[];
  label: string;
}>();

// A column nobody filled in (overload signatures carry no prose) is left out.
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
          <th scope="col">Type</th>
          <th v-if="hasDoc" scope="col">Description</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in params" :key="`${p.kind}-${p.name}`">
          <th scope="row" class="api-grid-name" data-label="Name">
            <code>{{ paramName(p) }}</code>
            <span class="api-grid-badges">
              <ApiBadge
                v-for="b in paramBadges(p)"
                :key="b.label"
                :label="b.label"
                :tone="b.tone"
              />
            </span>
          </th>
          <td data-label="Type">
            <ApiTypeText v-if="p.type" :text="p.type" :refs="refs" />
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
