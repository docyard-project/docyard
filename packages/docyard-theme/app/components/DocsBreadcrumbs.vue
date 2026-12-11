<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import type { PageBottomLink } from "~/composables/usePageToc";
import {
  apiBreadcrumbOptions,
  buildBreadcrumbTrail,
} from "~/utils/breadcrumbs";

const props = defineProps<{
  /** Title of the current page, preferred over its navigation title. */
  title?: string;
  /** Links shown at the end of the row (toc.bottom.placement "header"). */
  actions?: PageBottomLink[];
}>();

const route = useRoute();
const appConfig = useAppConfig();
const navigation = inject<Ref<ContentNavigationItem[]>>("navigation");
const tree = useExtendedNavigation(navigation);

const homeLabel = computed(
  () => appConfig.header?.title || appConfig.docyard?.name || "Home",
);

// Generated API reference routes have trail options of their own (see
// apiBreadcrumbOptions).
const { manifest } = useApiManifest();

const trail = computed(() =>
  buildBreadcrumbTrail(
    route.path,
    tree.value,
    apiBreadcrumbOptions(
      route.path,
      manifest,
      homeLabel.value,
      props.title,
    ) ?? {
      homeLabel: homeLabel.value,
      currentTitle: props.title,
    },
  ),
);
</script>

<template>
  <nav class="dy-breadcrumbs" aria-label="Breadcrumb">
    <ol class="dy-breadcrumbs-list">
      <li
        v-for="(crumb, index) in trail"
        :key="index"
        class="dy-breadcrumbs-item"
      >
        <span v-if="index > 0" class="dy-breadcrumbs-sep" aria-hidden="true"
          >/</span
        >
        <span v-if="crumb.current" aria-current="page">{{ crumb.label }}</span>
        <NuxtLink v-else-if="crumb.to" :to="crumb.to">{{
          crumb.label
        }}</NuxtLink>
        <span v-else>{{ crumb.label }}</span>
      </li>
    </ol>
    <div v-if="actions?.length" class="dy-breadcrumbs-actions">
      <ULink
        v-for="(link, index) in actions"
        :key="index"
        :to="link.to"
        :target="link.target"
        class="dy-breadcrumbs-action"
      >
        <UIcon v-if="link.icon" :name="link.icon" aria-hidden="true" />
        <span>{{ link.label }}</span>
      </ULink>
    </div>
  </nav>
</template>
