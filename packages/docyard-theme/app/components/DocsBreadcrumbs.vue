<script setup lang="ts">
import type { ContentNavigationItem } from "@nuxt/content";
import type { PageBottomLink } from "~/composables/usePageToc";
import {
  apiBreadcrumbOptions,
  buildBreadcrumbTrail,
} from "~/utils/breadcrumbs";
import { navItemContainsRoute } from "~/utils/sidebarSections";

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

// With navigation "header" the header names the section and the sidebar
// lists its children, so the trail starts below the section. A section with
// no children has no sidebar, and its pages keep the whole trail.
const { mode } = useNavigation();
const below = computed(() => {
  if (mode.value !== "header") return undefined;
  const section = tree.value.find((item) =>
    navItemContainsRoute(item, route.path),
  );
  return section?.children?.length ? section.path : undefined;
});

const trail = computed(() =>
  buildBreadcrumbTrail(route.path, tree.value, {
    ...(apiBreadcrumbOptions(
      route.path,
      manifest,
      homeLabel.value,
      props.title,
    ) ?? {
      homeLabel: homeLabel.value,
      currentTitle: props.title,
    }),
    below: below.value,
  }),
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
        <span v-if="crumb.current" aria-current="page"
          ><code v-if="crumb.code">{{ crumb.label }}</code
          ><template v-else>{{ crumb.label }}</template></span
        >
        <NuxtLink v-else-if="crumb.to" :to="crumb.to"
          ><code v-if="crumb.code">{{ crumb.label }}</code
          ><template v-else>{{ crumb.label }}</template></NuxtLink
        >
        <span v-else
          ><code v-if="crumb.code">{{ crumb.label }}</code
          ><template v-else>{{ crumb.label }}</template></span
        >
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
