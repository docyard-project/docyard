<script setup lang="ts">
export interface InlineAuthor {
  name: string;
  avatar?: string;
}

const props = defineProps<{
  author?: string | InlineAuthor;
  date?: string;
}>();

const appConfig = useAppConfig();

const resolved = computed<InlineAuthor | undefined>(() => {
  if (!props.author) return undefined;
  if (typeof props.author === "string") {
    const found = appConfig.docyard?.authors?.[props.author];
    if (!found) {
      console.warn(
        `[DocyardAuthorByline] unknown author key "${props.author}" — check docyard.authors in app.config.ts`,
      );
    }
    return found;
  }
  return props.author;
});
</script>

<template>
  <div v-if="resolved || date" class="byline">
    <img
      v-if="resolved?.avatar"
      :src="resolved.avatar"
      :alt="resolved.name"
      class="byline-avatar"
    />
    <span v-if="resolved" class="byline-name">{{ resolved.name }}</span>
    <span v-if="resolved && date" class="byline-sep">&middot;</span>
    <time v-if="date" :datetime="date" class="byline-date">{{ date }}</time>
  </div>
</template>

<style scoped>
.byline {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-family: var(--font-sans);
  font-size: 0.85rem;
  color: var(--ui-text-muted);
}
.byline-avatar {
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  object-fit: cover;
}
.byline-name {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.byline-sep {
  color: var(--ui-text-dimmed);
}
</style>
