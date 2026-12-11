<script setup lang="ts">
// Icon-only social links — narrower than DocyardHeroLink's full CTA-button
// shape (label/variant/color/target/...), so kept as its own named type
// rather than reusing that one or leaving this shape anonymous.
export interface SocialLink {
  icon: string;
  href: string;
}
export interface TeamMember {
  name: string;
  role?: string;
  avatar?: string;
  links?: SocialLink[];
}
defineProps<{ members: TeamMember[] }>();
</script>

<template>
  <div class="team-grid">
    <article v-for="member in members" :key="member.name" class="team-card">
      <img
        v-if="member.avatar"
        :src="member.avatar"
        :alt="member.name"
        class="team-avatar"
      />
      <div class="team-info">
        <p class="team-name">{{ member.name }}</p>
        <p v-if="member.role" class="team-role">{{ member.role }}</p>
        <div v-if="member.links?.length" class="team-links">
          <a
            v-for="link in member.links"
            :key="link.href"
            :href="link.href"
            target="_blank"
            rel="noopener"
            class="team-link"
          >
            <Icon :name="link.icon" />
          </a>
        </div>
      </div>
    </article>
  </div>
</template>

<style scoped>
.team-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
  gap: 1.5rem;
}
.team-card {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.team-avatar {
  width: 100%;
  aspect-ratio: 1;
  object-fit: cover;
  border-radius: 2px;
  border: 1px solid var(--ui-border);
}
.team-info {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}
.team-name {
  margin: 0;
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.05rem;
  color: var(--ui-text-highlighted);
}
.team-role {
  margin: 0;
  font-family: var(--font-sans);
  font-size: 0.85rem;
  color: var(--ui-text-muted);
}
.team-links {
  display: flex;
  gap: 0.6rem;
  margin-top: 0.35rem;
}
.team-link {
  color: var(--ui-text-dimmed);
}
.team-link:hover {
  color: var(--ui-primary);
}
</style>
