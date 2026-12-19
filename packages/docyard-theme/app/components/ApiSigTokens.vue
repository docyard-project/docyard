<script setup lang="ts">
import type { SigToken } from "../utils/apiSignature";
import { apiLinkHref } from "../utils/apiRoute";

// The colored, linked pieces of one line of a signature. Every piece is
// shown as text.
defineProps<{ tokens: SigToken[] }>();

const context = useApiContext();
</script>

<template>
  <template v-for="(token, i) in tokens" :key="i"
    ><NuxtLink
      v-if="token.id"
      :to="apiLinkHref(context.mount, token.id)"
      class="api-sig-link"
      >{{ token.text }}</NuxtLink
    ><a
      v-else-if="token.url"
      :href="token.url"
      target="_blank"
      rel="noopener noreferrer"
      class="api-sig-link"
      >{{ token.text }}</a
    ><span v-else-if="token.cls !== 'plain'" :class="`api-tok-${token.cls}`">{{
      token.text
    }}</span
    ><template v-else>{{ token.text }}</template></template
  >
</template>
