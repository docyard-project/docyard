<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import { headerLevels } from "../utils/headerSubnav";

// The second row of navigation "header": the active section's children, in
// a full-width band stuck under the site header (large screens; the mobile
// drawer lists the whole tree). Renders nothing in the other modes and for
// a section without groups. See headerLevels.
const props = defineProps<{ navigation: ContentNavigationItem[] }>();
const route = useRoute();
const { mode } = useNavigation();

const items = computed(() =>
  mode.value === "header"
    ? headerLevels(props.navigation, route.path).subnav.map((entry) => ({
        label: entry.label,
        to: entry.to,
        active: entry.active || undefined,
      }))
    : [],
);
</script>

<template>
  <div v-if="items.length" class="dy-subnav">
    <div class="dy-subnav-inner">
      <UNavigationMenu
        aria-label="Section navigation"
        :items="items"
        variant="link"
        class="dy-subnav-menu"
      />
    </div>
  </div>
</template>
