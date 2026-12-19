<script setup lang="ts">
import type { ItemSummary } from "../types/docyard-api";
import { anchorId, idNames } from "../utils/apiId";
import { qualifiedName } from "../utils/apiLabels";
import { apiSlugLinkHref } from "../utils/apiRoute";

// One member of a type or module: name (a link to the member's own page, the
// deep link), badges, signature, and summary, with an anchor so the card can
// be linked to from the page it sits on.
const props = defineProps<{ member: ItemSummary }>();

const context = useApiContext();
const id = computed(() => anchorId(props.member.id));
const href = computed(() =>
  apiSlugLinkHref(context.value.mount, props.member.slug),
);
// "Base.member": the member and the type it comes from.
const origin = computed(() => {
  const from = props.member.inheritedFrom;
  if (!from) return null;
  const names = idNames(from);
  return qualifiedName(context.value, names.slice(-2));
});
</script>

<template>
  <article class="api-card" :data-deprecated="member.deprecated || undefined">
    <!-- The places of the items below a member without a page of its own. -->
    <span
      v-for="anchor in member.anchors ?? []"
      :id="anchor"
      :key="anchor"
      class="api-card-anchor"
    />
    <header class="api-card-head">
      <ApiHeading :id="id" :level="3">
        <NuxtLink :to="href" class="api-card-name">{{ member.name }}</NuxtLink>
      </ApiHeading>
      <ApiMemberBadges :item="member" />
    </header>
    <ApiSignature
      v-if="member.signature"
      :signature="member.signature"
      :refs="member.refs"
      :label="`Signature of ${member.name}`"
    />
    <p v-if="member.aliasOf" class="api-card-note">
      Defined in <ApiItemLink :id="member.aliasOf" />.
    </p>
    <p v-else-if="member.inheritedFrom && origin" class="api-card-note">
      Inherited from <ApiItemLink :id="member.inheritedFrom" :label="origin" />.
    </p>
    <div v-if="member.summary" class="api-card-summary">
      <ApiMarkdown :text="member.summary" inline />
    </div>
  </article>
</template>

<style scoped>
.api-card {
  padding: 0.9rem 1.1rem 1rem;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius, 0.375rem);
  background: var(--ui-bg);
  min-width: 0;
}
.api-card-anchor {
  display: block;
  height: 0;
  scroll-margin-top: 5rem;
}
.api-card[data-deprecated] {
  border-color: color-mix(in oklab, var(--ui-warning) 45%, var(--ui-border));
}
.api-card-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.35rem 0.75rem;
}
.api-card-head :deep(.api-heading) {
  margin: 0;
  font-family: var(--font-mono);
  font-size: 1.02rem;
  font-weight: 600;
  line-height: 1.35;
}
.api-card-name {
  color: var(--ui-text-highlighted);
  text-decoration: none;
}
.api-card-name:hover {
  color: var(--ui-primary);
  text-decoration: underline;
}
.api-card :deep(.api-sig) {
  margin-block: 0.6rem 0.5rem;
  padding: 0.5rem 0.75rem;
}
.api-card-summary {
  font-size: 0.96rem;
  color: var(--ui-text);
  line-height: 1.5;
}
.api-card-note {
  margin: 0.25rem 0 0.4rem;
  font-size: 0.85rem;
  color: var(--ui-text-muted);
}
</style>
