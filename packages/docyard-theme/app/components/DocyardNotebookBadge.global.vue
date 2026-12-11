<template>
  <UTooltip
    text="This page is rendered from a Jupyter notebook; its outputs come from running the code cells as written."
  >
    <span class="dnb-badge">
      <UIcon name="i-simple-icons-jupyter" class="dnb-badge-icon" />
      Notebook
    </span>
  </UTooltip>
</template>

<style scoped>
.dnb-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.2rem 0.6rem;
  border-radius: var(--ui-radius);
  border: 1px solid var(--ui-border);
  background: var(--ui-bg-elevated);
  font-family: var(--font-sans);
  font-size: 0.72rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-muted);
  cursor: default;
}
.dnb-badge-icon {
  color: #f37626;
  flex: none;
}
</style>
