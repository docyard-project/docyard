<script setup lang="ts">
import type { MemberGroup } from "../utils/apiMembers";

// One heading and the cards of the members under it, in source order.
defineProps<{
  group: MemberGroup;
  id: string;
}>();
</script>

<template>
  <section :aria-labelledby="id" class="api-members">
    <ApiHeading :id="id">
      {{ group.label }}
      <span class="api-members-count" aria-hidden="true">{{
        group.items.length
      }}</span>
    </ApiHeading>
    <ul class="api-cards" :aria-label="group.label">
      <li v-for="m in group.items" :key="m.id">
        <ApiMemberCard :member="m" />
      </li>
    </ul>
  </section>
</template>

<style scoped>
.api-members-count {
  margin-inline-start: 0.5rem;
  font-family: var(--font-mono);
  font-size: 0.7em;
  font-weight: 400;
  color: var(--ui-text-dimmed);
}
.api-cards {
  display: grid;
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
/* The docs prose styles list items; a card list has its own look. */
.api-cards > li {
  margin: 0;
  padding: 0;
  font-size: inherit;
  min-width: 0;
}
.api-cards > li::marker {
  content: "";
}
</style>
