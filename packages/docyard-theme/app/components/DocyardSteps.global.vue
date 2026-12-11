<script setup lang="ts">
// Numbered procedural steps, authored in Markdown as a nested MDC block:
//
//   :::docyard-steps
//   ::docyard-step{title="…"}
//   ```sh
//   …
//   ```
//   ::
//   :::
//
// The wrapper scopes the CSS counter that DocyardStep increments, and groups
// the steps with a top hairline to echo the landing's specimen list.
</script>

<template>
  <div class="steps">
    <slot />
  </div>
</template>

<style scoped>
.steps {
  counter-reset: dy-step;
  margin-block: clamp(1.5rem, 3vw, 2rem);
  border-top: 1px solid var(--ui-border);
}
</style>
