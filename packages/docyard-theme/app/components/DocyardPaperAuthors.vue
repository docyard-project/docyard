<script setup lang="ts">
export interface PaperAuthor {
  name: string;
  affiliation?: string;
  url?: string;
}
defineProps<{ authors: PaperAuthor[] }>();
</script>

<template>
  <ul class="paper-authors">
    <li v-for="author in authors" :key="author.name" class="paper-author">
      <a v-if="author.url" :href="author.url" target="_blank" rel="noopener">
        {{ author.name }}
      </a>
      <span v-else>{{ author.name }}</span>
      <span v-if="author.affiliation" class="paper-affiliation">
        {{ author.affiliation }}
      </span>
    </li>
  </ul>
</template>

<style scoped>
.paper-authors {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem 1.75rem;
  list-style: none;
  margin: 1.25rem 0 0;
  padding: 0;
}
.paper-author {
  font-family: var(--font-sans);
  font-size: 0.95rem;
  color: var(--ui-text-highlighted);
  display: flex;
  flex-direction: column;
}
.paper-author a {
  color: inherit;
  text-decoration: underline;
  text-decoration-thickness: 1px;
  text-underline-offset: 3px;
}
.paper-affiliation {
  font-size: 0.78rem;
  color: var(--ui-text-dimmed);
}
</style>
