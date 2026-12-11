<script setup lang="ts">
import type { DocyardRef } from "../types/docyard-api";

// Returns, Yields, and Raises: a type on the left and what it means on the
// right. A row names its type through `id` (a documented item) or through
// the item's `refs`.
export interface TypedRow {
  type?: string;
  id?: string;
  doc?: string;
}

const props = defineProps<{
  rows: TypedRow[];
  refs?: DocyardRef[];
  label: string;
}>();

// A column nobody filled in (overload returns carry no prose) is left out.
const hasDoc = computed(() => props.rows.some((r) => !!r.doc));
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
          <th scope="col">Type</th>
          <th v-if="hasDoc" scope="col">Description</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, i) in rows" :key="`${row.type}-${i}`">
          <th scope="row" class="api-grid-name" data-label="Type">
            <ApiTypeText
              v-if="row.type"
              :text="row.type"
              :refs="
                row.id
                  ? [{ text: row.type, id: row.id }, ...(refs ?? [])]
                  : refs
              "
            />
          </th>
          <td v-if="hasDoc" data-label="Description">
            <ApiMarkdown v-if="row.doc" :text="row.doc" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
