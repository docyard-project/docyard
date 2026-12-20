<script setup lang="ts">
// A bar above the site header that the family's root sets once for every site
// of the family ([family.bar] in its docyard.toml): the family's name, then
// links to sibling sites.
// It scrolls away with the page; the site header below stays sticky.
// The links stay on one line and scroll sideways when they do not fit;
// each side with more links past it fades out (data-more-left and
// data-more-right, set from the row's scroll position).
import { scrollFade } from "../utils/scrollFade";

const appConfig = useAppConfig();
const network = computed(() => appConfig.header?.network);

const row = ref<HTMLElement | null>(null);
const more = ref({ left: false, right: false });

function measure() {
  const el = row.value;
  if (!el) {
    more.value = { left: false, right: false };
    return;
  }
  more.value = scrollFade({
    scrollLeft: el.scrollLeft,
    scrollWidth: el.scrollWidth,
    clientWidth: el.clientWidth,
    rtl: getComputedStyle(el).direction === "rtl",
  });
}

// The row is measured again when its size or its links change, such as
// when the family's sites.json replaces them after the page has mounted.
let resize: ResizeObserver | undefined;
onMounted(() => {
  resize = new ResizeObserver(measure);
  watch(
    row,
    (el, old) => {
      if (old) resize?.unobserve(old);
      if (el) resize?.observe(el);
      measure();
    },
    { immediate: true },
  );
  watch(
    () => network.value?.links,
    () => nextTick(measure),
    { deep: true },
  );
});
onBeforeUnmount(() => resize?.disconnect());
</script>

<template>
  <div v-if="network" class="dy-network">
    <div class="dy-network-inner">
      <ULink :to="network.url || '/'" class="dy-network-name">
        <span v-if="network.mark" class="dy-network-mark">{{
          network.mark
        }}</span>
        <span v-if="network.label" class="dy-network-label">{{
          network.label
        }}</span>
      </ULink>
      <nav
        v-if="network.links?.length"
        ref="row"
        class="dy-network-links"
        aria-label="Related sites"
        :data-more-left="more.left || undefined"
        :data-more-right="more.right || undefined"
        @scroll.passive="measure"
      >
        <ULink
          v-for="link in network.links"
          :key="link.to"
          :to="link.to"
          class="dy-network-link"
          >{{ link.label }}</ULink
        >
      </nav>
    </div>
  </div>
</template>

<style scoped>
.dy-network {
  background: var(--dy-network-bg, var(--ui-bg));
  color: var(--dy-network-color, var(--ui-text));
  border-bottom: var(--dy-network-border, 1px solid var(--ui-border));
}
.dy-network-inner {
  display: flex;
  align-items: center;
  gap: var(--dy-network-gap, 2rem);
  min-height: var(--dy-network-height, 2.75rem);
  padding-inline: var(--dy-network-pad, 1rem);
}
.dy-network-name {
  display: inline-flex;
  flex-shrink: 0;
  gap: 0.3em;
  font-family: var(--dy-network-font, var(--font-display, inherit));
  font-size: var(--dy-network-name-size, 1rem);
  font-weight: var(--dy-network-name-weight, 700);
  color: var(--dy-network-name-color, currentColor);
  text-decoration: none;
}
.dy-network-mark {
  color: var(--dy-network-mark-color, var(--ui-primary));
}
/* The links keep to one line and scroll sideways; the scrollbar is hidden,
 * and a side with more links past it fades out over --dy-network-fade
 * (main.css holds its default). The same width as scroll padding keeps a
 * link that gets keyboard focus clear of the fade. */
.dy-network-links {
  display: flex;
  flex-wrap: nowrap;
  gap: var(--dy-network-link-gap, 1.5rem);
  min-width: 0;
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scroll-padding-inline: var(--dy-network-fade);
  scrollbar-width: none;
  --dy-network-fade-left: 0px;
  --dy-network-fade-right: 0px;
}
.dy-network-links::-webkit-scrollbar {
  display: none;
}
.dy-network-links[data-more-left] {
  --dy-network-fade-left: var(--dy-network-fade);
}
.dy-network-links[data-more-right] {
  --dy-network-fade-right: var(--dy-network-fade);
}
.dy-network-links[data-more-left],
.dy-network-links[data-more-right] {
  -webkit-mask-image: linear-gradient(
    to right,
    transparent,
    #000 var(--dy-network-fade-left),
    #000 calc(100% - var(--dy-network-fade-right)),
    transparent
  );
  mask-image: linear-gradient(
    to right,
    transparent,
    #000 var(--dy-network-fade-left),
    #000 calc(100% - var(--dy-network-fade-right)),
    transparent
  );
}
.dy-network-link {
  flex-shrink: 0;
  white-space: nowrap;
  font-size: var(--dy-network-link-size, 0.9rem);
  color: var(--dy-network-link-color, currentColor);
  text-decoration: none;
}
.dy-network-link:hover {
  color: var(--dy-network-link-hover, var(--ui-primary));
}
</style>
