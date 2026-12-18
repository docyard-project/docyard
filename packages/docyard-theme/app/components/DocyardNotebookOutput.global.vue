<template>
  <!-- The wrapper is the output's box; the label is its header row. When the
       output directly follows a code cell, main.css joins the two into one
       block (see "Notebook cells" there). -->
  <div class="docyard-nb-output-wrap" :data-kind="kind">
    <span class="docyard-nb-output-label">{{
      kind === "error" ? "Error" : "Output"
    }}</span>
    <!-- eslint-disable vue/no-v-html -->
    <div
      v-if="kind === 'html'"
      class="docyard-nb-output docyard-nb-output--html"
      v-html="text"
    />
    <!-- eslint-enable vue/no-v-html -->
    <pre v-else class="docyard-nb-output"><code>{{ text }}</code></pre>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  // stream (stdout/stderr) | result (text/plain) | error (traceback) | html
  kind: "stream" | "result" | "error" | "html";
  // base64-encoded UTF-8 payload (avoids quoting issues in MDC attributes)
  data: string;
  // base64-encoded text/plain alternative of an html output, read by the
  // Markdown converter; the page itself does not show it
  plain?: string;
}>();

// Rich `text/html` outputs are rendered as-is (trusted mode): notebook source
// is dev-authored, the same trust level as raw HTML in Markdown content. This
// renders server-side, and avoids pulling a DOM-shimming sanitizer into the
// prerender/client bundle (which balloons the static build).
const text = computed(() => decode(props.data));

function decode(b64: string): string {
  if (!b64) return "";
  // Prefer Node's Buffer when present; `import.meta.server` is also true on edge
  // runtimes (Workers/Edge) where Buffer is unavailable, so feature-detect it.
  if (typeof Buffer !== "undefined") {
    return Buffer.from(b64, "base64").toString("utf8");
  }
  try {
    const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
    return new TextDecoder().decode(bytes);
  } catch {
    return "";
  }
}
</script>

<style scoped>
/* Same border, radius, and type as a regular code block, on a slightly
 * muted ground so output reads as distinct from the source above it. */
.docyard-nb-output-wrap {
  margin-block: 1.25rem;
  border: 1px solid
    var(
      --ui-border-accented,
      color-mix(in oklab, currentColor 18%, transparent)
    );
  border-radius: 10px;
  background: color-mix(in oklab, var(--ui-bg-muted) 60%, var(--ui-bg));
  overflow: hidden;
}
.docyard-nb-output-wrap[data-kind="error"] {
  border-color: color-mix(in oklab, var(--ui-error) 45%, var(--ui-bg));
  background: color-mix(in oklab, var(--ui-error) 5%, var(--ui-bg));
}

.docyard-nb-output-label {
  display: block;
  padding: 0.55rem 1.25rem 0;
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  line-height: 1.2;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  font-weight: 700;
  color: var(--ui-text-dimmed);
}
.docyard-nb-output-wrap[data-kind="error"] .docyard-nb-output-label {
  color: var(--ui-error);
}

/* The box belongs to the wrapper, so the inner pre drops the chrome that
 * the prose and preset rules give every pre. !important is needed because
 * some presets style all pre elements with !important. */
.docyard-nb-output {
  margin: 0 !important;
  padding: 0.4rem 1.25rem 0.85rem !important;
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
  overflow-x: auto;
  font-size: 0.83rem;
  line-height: 1.45;
}
.docyard-nb-output > code {
  font-family: var(--font-mono);
}

/* Rich HTML output (pandas and similar emit plain tables): give the table
 * the header row, rules, and cell padding of a prose table. A row made only
 * of th cells is a header row, wherever the notebook put it. */
.docyard-nb-output--html {
  font-family: var(--font-sans);
}
.docyard-nb-output--html :deep(table) {
  border-collapse: collapse;
  min-width: 50%;
  margin: 0.25rem 0;
  font-size: 0.85rem;
  font-variant-numeric: tabular-nums;
  background: var(--ui-bg);
  border: 1px solid var(--ui-border);
}
.docyard-nb-output--html :deep(:is(th, td)) {
  padding: 0.45rem 0.9rem;
  border-bottom: 1px solid var(--ui-border);
  text-align: left;
  vertical-align: top;
}
.docyard-nb-output--html :deep(th) {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.docyard-nb-output--html :deep(:is(thead tr, tr:not(:has(> td))) > th) {
  background: var(--ui-bg-elevated);
  border-bottom-color: var(--ui-border-accented);
}
.docyard-nb-output--html :deep(tr:last-child > :is(th, td)) {
  border-bottom: 0;
}
</style>
