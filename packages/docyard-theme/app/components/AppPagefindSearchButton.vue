<script setup lang="ts">
// Search trigger for the Pagefind backend, styled to match Nuxt UI's built-in
// UContentSearchButton (used by the default "content" backend). Opening is
// shared with AppPagefindSearch through useSearchBackend's `open` state.
//
// Three looks: the default outline button with a label from sm up, `collapsed`
// for an icon-only ghost button, and `field` for an input-styled button with
// placeholder text and the shortcut hint (the header's sidebar-mode search).
const props = defineProps<{
  collapsed?: boolean;
  field?: boolean;
}>();
const { open } = useSearchBackend();
</script>

<template>
  <UButton
    v-if="props.collapsed"
    color="neutral"
    variant="ghost"
    icon="i-lucide-search"
    aria-label="Search"
    square
    @click="open = true"
  />
  <UButton
    v-else
    color="neutral"
    variant="outline"
    icon="i-lucide-search"
    aria-label="Search"
    @click="open = true"
  >
    <span :class="props.field ? 'truncate' : 'hidden sm:inline-flex'"
      >Search…</span
    >
    <template #trailing>
      <div
        data-slot="trailing"
        class="flex items-center gap-0.5"
        :class="props.field ? 'ms-auto' : 'ms-6'"
      >
        <UKbd value="meta" />
        <UKbd value="k" />
      </div>
    </template>
  </UButton>
</template>
