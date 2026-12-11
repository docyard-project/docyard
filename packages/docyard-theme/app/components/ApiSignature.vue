<script setup lang="ts">
import type { DocyardRef } from "../types/docyard-api";
import { layoutSignature, tokenizeSignature } from "../utils/apiSignature";

// A declaration as the language writes it: colored by token kind, with the
// names that resolve linked, one parameter per line when it is long, and
// wrapping instead of scrolling sideways.
const props = defineProps<{
  signature: string;
  refs?: DocyardRef[];
  /** Label for assistive technology. */
  label?: string;
}>();

const context = useApiContext();

const layout = computed(() =>
  layoutSignature(props.signature, context.value.language),
);
const single = computed(() =>
  tokenizeSignature(props.signature, context.value.language, props.refs),
);
const split = computed(() => {
  const l = layout.value;
  if (!l) return null;
  const language = context.value.language;
  return {
    head: tokenizeSignature(l.head, language, props.refs),
    params: l.params.map((p) => tokenizeSignature(p, language, props.refs)),
    tail: tokenizeSignature(l.tail, language, props.refs),
  };
});
</script>

<template>
  <div class="api-sig" role="group" :aria-label="label ?? 'Signature'">
    <code class="api-sig-code">
      <template v-if="split">
        <span class="api-sig-line"><ApiSigTokens :tokens="split.head" /></span>
        <span
          v-for="(param, i) in split.params"
          :key="i"
          class="api-sig-line api-sig-param"
          ><ApiSigTokens :tokens="param" /><span
            v-if="i < split.params.length - 1"
            class="api-tok-punct"
            >,</span
          ></span
        >
        <span class="api-sig-line"><ApiSigTokens :tokens="split.tail" /></span>
      </template>
      <ApiSigTokens v-else :tokens="single" />
    </code>
  </div>
</template>

<style scoped>
.api-sig {
  margin-block: 1rem;
  padding: 0.85rem 1.1rem;
  border: 1px solid var(--ui-border-accented, var(--ui-border));
  border-radius: var(--ui-radius, 0.375rem);
  background: var(--shiki-background, var(--ui-bg-elevated));
  color: var(--shiki-foreground, var(--ui-text));
  max-width: 100%;
}
.api-sig-code {
  display: block;
  padding: 0;
  border: 0;
  background: transparent;
  font-family: var(--font-mono);
  font-size: 0.85rem;
  line-height: 1.55;
  color: inherit;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.api-sig-line {
  display: block;
}
/* A parameter is indented one level; its wrapped lines hang under its
 * first line. */
.api-sig-param {
  padding-inline-start: 6ch;
  text-indent: -2ch;
}
</style>
