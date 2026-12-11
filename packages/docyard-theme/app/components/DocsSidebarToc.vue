<script setup lang="ts">
import type { TocLink } from "@nuxt/content";

// The current page's headings listed in the sidebar (toc.placement
// "sidebar"): h2 entries with their h3 entries nested one level below,
// each linking to its anchor. Renders nothing for an empty list. The link
// for the heading currently being read carries data-current.
defineProps<{ links: TocLink[]; nested?: boolean }>();
const current = usePageTocCurrent();
</script>

<template>
  <ul
    v-if="links.length"
    :class="nested ? 'dy-sidebar-toc-children' : 'dy-sidebar-toc'"
  >
    <li
      v-for="link in links"
      :key="link.id"
      class="dy-sidebar-toc-item"
      :data-depth="link.depth"
    >
      <NuxtLink
        :to="`#${link.id}`"
        class="dy-sidebar-toc-link"
        :data-current="link.id === current ? '' : undefined"
      >
        {{ link.text }}
      </NuxtLink>
      <DocsSidebarToc
        v-if="link.children?.length"
        :links="link.children"
        nested
      />
    </li>
  </ul>
</template>
