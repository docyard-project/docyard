<script setup lang="ts">
import { ref } from "vue";

const props = defineProps<{
  code?: string;
  language?: string;
  filename?: string;
  highlights?: number[];
  meta?: string | null;
  class?: string;
}>();

const copied = ref(false);
let resetTimer: ReturnType<typeof setTimeout> | undefined;

async function copy() {
  const text = props.code ?? "";
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    copied.value = true;
    clearTimeout(resetTimer);
    resetTimer = setTimeout(() => {
      copied.value = false;
    }, 2000);
  } catch {
    // Clipboard API unavailable (insecure context / denied permission);
    // fail silently rather than throw inside a render-adjacent handler.
  }
}
</script>

<template>
  <ClientOnly v-if="language === 'mermaid'">
    <Mermaid :source="code ?? ''" />
    <template #fallback>
      <div class="prose-pre-mermaid-fallback">Loading diagram...</div>
    </template>
  </ClientOnly>
  <div
    v-else
    class="docyard-code-block"
    :data-language="language || undefined"
    :data-filename="filename || undefined"
  >
    <div v-if="filename" class="docyard-code-block__title">
      {{ filename }}
    </div>
    <button
      type="button"
      class="docyard-code-block__copy"
      :data-copied="copied ? '' : undefined"
      :aria-label="copied ? 'Copied' : 'Copy code to clipboard'"
      @click="copy"
    >
      <svg
        v-if="copied"
        class="docyard-code-block__icon"
        viewBox="0 0 16 16"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M13.5 4.5 6 12l-3.5-3.5"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      <svg
        v-else
        class="docyard-code-block__icon"
        viewBox="0 0 16 16"
        fill="none"
        aria-hidden="true"
      >
        <rect
          x="5.25"
          y="5.25"
          width="8"
          height="8"
          rx="1.5"
          stroke="currentColor"
          stroke-width="1.5"
        />
        <path
          d="M10.75 5.25V3.75A1.5 1.5 0 0 0 9.25 2.25h-5.5A1.5 1.5 0 0 0 2.25 3.75v5.5a1.5 1.5 0 0 0 1.5 1.5h1.5"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      <span class="docyard-code-block__label">{{
        copied ? "Copied" : "Copy"
      }}</span>
    </button>
    <pre :class="['prose-pre', props.class]"><slot /></pre>
  </div>
</template>

<style scoped>
.docyard-code-block {
  position: relative;
  margin-block: 1.25rem;
}

/* The wrapper now owns the vertical rhythm and reserves room on the right so
 * the copy button never overlaps a single-line listing. The pre keeps its
 * border / background / highlighting from main.css. */
.docyard-code-block > .prose-pre {
  margin-block: 0;
  padding-right: 3.25rem;
}

/* Filename bar: a plain strip joined to the top of the listing, sharing its
 * border. The listing loses its top radius so the two read as one box. */
.docyard-code-block__title {
  padding: 0.4rem 1.25rem;
  padding-right: 5rem;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  line-height: 1.45;
  color: var(--ui-text-muted);
  background: var(--ui-bg-muted);
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 18%, transparent)
    );
  border-bottom: 0;
  border-radius: 10px 10px 0 0;
  overflow-wrap: anywhere;
}

.docyard-code-block[data-filename] > .prose-pre {
  border-top-left-radius: 0;
  border-top-right-radius: 0;
}

.docyard-code-block[data-filename] > .docyard-code-block__copy {
  top: 0.2rem;
}

.docyard-code-block__copy {
  position: absolute;
  top: 0.5rem;
  right: 0.5rem;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.25rem 0.45rem;
  border-radius: 2px;
  font-family: var(--font-sans);
  font-size: 0.72rem;
  line-height: 1;
  cursor: pointer;
  /* a11y: opacity < ~85% on near-white backgrounds makes any text color fail
   * 4.5:1 (WCAG AA). Use color + border transitions instead of opacity to
   * achieve the "ghost until hover" look at full opacity throughout. */
  color: oklch(48% 0.005 80);
  border: 1px solid transparent;
  background: transparent;
  transition:
    color 0.15s ease,
    border-color 0.15s ease,
    background-color 0.15s ease;
}

.docyard-code-block:hover .docyard-code-block__copy,
.docyard-code-block__copy:focus-visible {
  color: var(--ui-text);
  border-color: var(--ui-border-accented, var(--ui-border));
  background: var(--ui-bg, white);
}

.docyard-code-block__copy:hover {
  color: var(--ui-text-highlighted);
  border-color: var(--ui-border-inverted, var(--ui-text-muted));
  background: var(--ui-bg, white);
}

.docyard-code-block__copy[data-copied] {
  opacity: 1;
  color: var(--ui-primary);
  border-color: var(--ui-primary);
}

.docyard-code-block__icon {
  width: 0.9em;
  height: 0.9em;
  flex: none;
}

.docyard-code-block__label {
  font-weight: 500;
}

@media (prefers-reduced-motion: reduce) {
  .docyard-code-block__copy {
    transition: none;
  }
}

.prose-pre-mermaid-fallback {
  padding: 1.25rem;
  border: 1px dashed var(--ui-border);
  border-radius: 2px;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--ui-text-dimmed);
  text-align: center;
  margin-block: 1.5rem;
}
</style>
