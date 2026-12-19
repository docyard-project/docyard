<script setup lang="ts">
import {
  pageActions,
  pageLinkAddress,
  type PageAction,
} from "~/utils/pageMarkdown";

// The page actions after a page's body: copy the page's Markdown, view it,
// and copy the page's link. Search leaves the row out of the page's text.
const props = defineProps<{
  /** The page's Markdown address under the base path, null without one. */
  markdownHref: string | null;
}>();

const actions = computed(() => pageActions(props.markdownHref));

// The action whose label reads "Copied", for two seconds after a copy.
const copied = ref<PageAction["kind"] | null>(null);
let resetTimer: ReturnType<typeof setTimeout> | undefined;

function markCopied(kind: PageAction["kind"]) {
  copied.value = kind;
  clearTimeout(resetTimer);
  resetTimer = setTimeout(() => {
    copied.value = null;
  }, 2000);
}

async function markdownText(href: string): Promise<string> {
  const response = await fetch(href);
  if (!response.ok) throw new Error(`${href}: ${response.status}`);
  return response.text();
}

// Writes text that is still being fetched. Safari allows a clipboard write
// only during the click, so the write starts then and takes the text as a
// promise; writeText serves a browser without ClipboardItem.
async function writeLater(text: Promise<string>) {
  if (typeof ClipboardItem === "undefined") {
    await navigator.clipboard.writeText(await text);
    return;
  }
  const blob = text.then((t) => new Blob([t], { type: "text/plain" }));
  await navigator.clipboard.write([new ClipboardItem({ "text/plain": blob })]);
}

// The Clipboard API exists only in secure contexts (HTTPS, localhost). A
// copy that fails, for want of the API, the permission, or the Markdown,
// leaves the label as it is and logs the reason.
async function copy(kind: PageAction["kind"]) {
  if (typeof navigator === "undefined" || !navigator.clipboard) return;
  try {
    if (kind === "copy-link") {
      await navigator.clipboard.writeText(pageLinkAddress(location.href));
    } else if (props.markdownHref) {
      await writeLater(markdownText(props.markdownHref));
    }
    markCopied(kind);
  } catch (err) {
    console.error("Failed to copy", err);
  }
}

onBeforeUnmount(() => clearTimeout(resetTimer));
</script>

<template>
  <div class="dy-page-actions" data-pagefind-ignore>
    <template v-for="action in actions" :key="action.kind">
      <a
        v-if="action.kind === 'view-markdown'"
        :href="markdownHref!"
        class="dy-page-action"
      >
        <UIcon :name="action.icon" aria-hidden="true" />
        <span>{{ action.label }}</span>
      </a>
      <button
        v-else
        type="button"
        class="dy-page-action"
        @click="copy(action.kind)"
      >
        <UIcon :name="action.icon" aria-hidden="true" />
        <span aria-live="polite">{{
          copied === action.kind ? "Copied" : action.label
        }}</span>
      </button>
    </template>
  </div>
</template>
