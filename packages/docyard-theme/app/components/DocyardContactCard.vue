<script setup lang="ts">
import type { NavLink } from "../app.config";

export interface Contact {
  email?: string;
  address?: string;
  hours?: string;
  links?: NavLink[];
}
defineProps<{ contact: Contact }>();
</script>

<template>
  <div class="contact-card">
    <dl class="contact-facts">
      <div v-if="contact.email" class="contact-fact">
        <dt>Email</dt>
        <dd>
          <a :href="`mailto:${contact.email}`">{{ contact.email }}</a>
        </dd>
      </div>
      <div v-if="contact.address" class="contact-fact">
        <dt>Address</dt>
        <dd>{{ contact.address }}</dd>
      </div>
      <div v-if="contact.hours" class="contact-fact">
        <dt>Hours</dt>
        <dd>{{ contact.hours }}</dd>
      </div>
    </dl>
    <div v-if="contact.links?.length" class="contact-links">
      <UButton
        v-for="(link, i) in contact.links"
        :key="i"
        v-bind="link"
        variant="outline"
      />
    </div>
  </div>
</template>

<style scoped>
.contact-card {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  padding-block: clamp(1.5rem, 3vw, 2.5rem);
}
.contact-facts {
  display: grid;
  gap: 1rem;
  margin: 0;
}
.contact-fact dt {
  font-family: var(--font-sans);
  font-variant-numeric: tabular-nums;
  font-size: 0.6875rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-dimmed);
}
.contact-fact dd {
  margin: 0.2rem 0 0;
  font-family: var(--font-sans);
  font-size: 1rem;
  color: var(--ui-text-highlighted);
}
.contact-links {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
}
</style>
