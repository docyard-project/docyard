<script setup lang="ts">
import { createApiReference } from "@scalar/api-reference";
// The viewer renders unstyled without its own stylesheet.
import "@scalar/api-reference/style.css";
import { openApiViewerConfig } from "../utils/openApiSummary";

// The Scalar viewer, mounted as its own small Vue app into a container this
// component renders. Keeping it apart from the site's app means its head
// handling and injections cannot depend on the site's context, and the
// container exists in the document before the viewer mounts, so a direct
// page load and a client-side navigation take the same path.
//
// The viewer reads its color mode once when it starts, so a change of the
// site's color mode restarts it (its colors themselves come from site
// tokens, see DocsOpenApi).
const props = defineProps<{
  specUrl: string;
  /** The spec declares servers, so a request can be sent. */
  testRequest: boolean;
}>();

const colorMode = useColorMode();
const dark = computed(() => colorMode.value === "dark");
const container = ref<HTMLElement | null>(null);

type Viewer = ReturnType<typeof createApiReference>;
let viewer: Viewer | undefined;

function start() {
  stop();
  if (!container.value) return;
  viewer = createApiReference(
    container.value,
    openApiViewerConfig({
      specUrl: props.specUrl,
      dark: dark.value,
      testRequest: props.testRequest,
    }),
  );
}

function stop() {
  viewer?.destroy();
  viewer = undefined;
  // The viewer marks the body with its own color mode classes.
  document.body.classList.remove("dark-mode", "light-mode");
}

onMounted(start);
watch([dark, () => props.specUrl, () => props.testRequest], start);
onBeforeUnmount(stop);
</script>

<template>
  <div ref="container" class="dy-openapi-embed" />
</template>

<style scoped>
.dy-openapi-embed {
  width: 100%;
  min-width: 0;
  min-height: 12rem;
}
</style>
