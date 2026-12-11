<script setup lang="ts">
import { MAIN_CONTENT_ID } from "../utils/landmarks";

// The first focusable element of every page: it jumps past the header and the
// navigation to the page's one main landmark (see MAIN_CONTENT_ID).
</script>

<template>
  <a :href="`#${MAIN_CONTENT_ID}`" class="dy-skip-link">Skip to content</a>
</template>

<style>
.dy-skip-link {
  position: fixed;
  top: 0.5rem;
  left: 0.5rem;
  z-index: 100;
  padding: 0.5rem 0.9rem;
  border-radius: var(--ui-radius, 0.375rem);
  background: var(--ui-bg);
  color: var(--ui-text-highlighted);
  font-size: 0.9rem;
  font-weight: 600;
  box-shadow: 0 0 0 2px var(--ui-primary);
  /* Out of sight until it takes focus, but still in the tab order. */
  transform: translateY(-200%);
  transition: transform 120ms ease;
}
.dy-skip-link:focus {
  transform: none;
}
/* The landmark takes focus only to start reading from it, so it shows no
 * outline. */
main[tabindex="-1"]:focus {
  outline: none;
}
@media (prefers-reduced-motion: reduce) {
  .dy-skip-link {
    transition: none;
  }
}
</style>
