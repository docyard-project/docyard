<script setup lang="ts">
import type { TocLink } from "@nuxt/content";
import type { PageBottomLink } from "~/composables/usePageToc";

// The "On this page" rail. Wraps UContentToc and adds stable state hooks on
// its links (`a[data-slot=link]`) that do not depend on the theme's color
// classes: `data-active` on every heading in view (what the highlight
// shows) and `data-current` on exactly one, the topmost heading in view or
// the last one above the viewport. The heading tracking itself is done by
// the page (publishPageToc), so the sidebar list shares it.
const props = withDefaults(
  defineProps<{
    links: TocLink[];
    title?: string;
    highlight?: boolean;
    /** Edit link and extra links listed under the rail. */
    bottomLinks?: PageBottomLink[];
    bottomTitle?: string;
  }>(),
  {
    highlight: false,
    title: undefined,
    bottomLinks: () => [],
    bottomTitle: "",
  },
);

const active = usePageTocActive();
const current = usePageTocCurrent();

// UContentToc renders a fragment (its reusable templates come first), so
// its root element is found by an attribute it forwards to that element.
const tocId = useId();

function rootElement(): HTMLElement | null {
  return document.querySelector<HTMLElement>(
    `[data-dy-toc="${CSS.escape(tocId)}"]`,
  );
}

function mark() {
  const root = rootElement();
  if (!root) return;
  const inView = new Set(active.value);
  for (const link of root.querySelectorAll<HTMLAnchorElement>(
    'a[data-slot="link"]',
  )) {
    let id = link.hash.slice(1);
    try {
      id = decodeURIComponent(id);
    } catch {
      // Keep the raw fragment.
    }
    link.toggleAttribute("data-active", inView.has(id));
    link.toggleAttribute("data-current", id === current.value);
  }
}

let mutations: MutationObserver | undefined;
onMounted(() => {
  mark();
  // The phone bar's collapsible content re-creates its links when opened.
  const root = rootElement();
  if (root) {
    mutations = new MutationObserver(mark);
    mutations.observe(root, { childList: true, subtree: true });
  }
});
watch([active, current, () => props.links], mark, { flush: "post" });
onUnmounted(() => mutations?.disconnect());
</script>

<template>
  <UContentToc
    :data-dy-toc="tocId"
    :highlight="highlight"
    :title="title"
    :links="links"
  >
    <!-- Only when there is something to show: an empty "bottom" config
         would otherwise draw a lone dashed rule. -->
    <template v-if="bottomLinks.length" #bottom>
      <div class="hidden lg:block space-y-6" :class="{ 'mt-6!': links.length }">
        <USeparator v-if="links.length" type="dashed" />

        <UPageLinks :title="bottomTitle" :links="bottomLinks" />
      </div>
    </template>
  </UContentToc>
</template>
