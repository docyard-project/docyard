<script setup lang="ts">
export interface Milestone {
  date: string;
  title: string;
  description?: string;
}
defineProps<{ milestones: Milestone[] }>();
</script>

<template>
  <ol class="timeline">
    <li v-for="(m, i) in milestones" :key="i" class="timeline-item">
      <span class="timeline-date">{{ m.date }}</span>
      <div class="timeline-body">
        <p class="timeline-title">{{ m.title }}</p>
        <p v-if="m.description" class="timeline-desc">{{ m.description }}</p>
      </div>
    </li>
  </ol>
</template>

<style scoped>
.timeline {
  list-style: none;
  margin: 0;
  padding: 0;
  border-left: 1px solid var(--ui-border);
}
.timeline-item {
  position: relative;
  padding: 0 0 1.75rem 1.5rem;
}
.timeline-item::before {
  content: "";
  position: absolute;
  left: -3px;
  top: 0.3rem;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--ui-primary);
}
.timeline-date {
  display: block;
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-dimmed);
  margin-bottom: 0.3rem;
}
.timeline-title {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.05rem;
  color: var(--ui-text-highlighted);
}
.timeline-desc {
  margin: 0.25rem 0 0;
  font-family: var(--font-sans);
  font-size: 0.92rem;
  color: var(--ui-text-muted);
}
</style>
