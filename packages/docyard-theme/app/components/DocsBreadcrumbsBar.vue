<script setup lang="ts">
// Full-width breadcrumb band under the site header, for
// docyard.breadcrumbs "bar". Renders nothing in the other modes and on the
// landing page.
const appConfig = useAppConfig();
const route = useRoute();
const error = useError();
const placement = useTocBottomPlacement();
const bottomLinks = usePageBottomLinks();

const show = computed(
  () =>
    appConfig.docyard?.breadcrumbs === "bar" &&
    route.path !== "/" &&
    !error.value,
);
const actions = computed(() =>
  placement.value === "header" ? bottomLinks.value : [],
);
</script>

<template>
  <div v-if="show" class="dy-breadcrumbs-bar">
    <div class="dy-breadcrumbs-bar-inner">
      <DocsBreadcrumbs :actions="actions" />
    </div>
  </div>
</template>
