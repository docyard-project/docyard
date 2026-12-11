<script setup lang="ts">
// A table of API prose inside a scrolling region, so a wide table never
// widens the page.
</script>

<template>
  <div class="api-md-table" role="region" tabindex="0" aria-label="Table">
    <table>
      <slot />
    </table>
  </div>
</template>

<style scoped>
.api-md-table {
  max-width: 100%;
  overflow-x: auto;
  margin-block: 0.9rem;
}
.api-md-table:focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 2px;
}
.api-md-table table {
  margin: 0;
}
</style>
