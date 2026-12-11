<script setup lang="ts">
import mermaid from "mermaid";

const props = defineProps<{
  source: string;
}>();

const container = ref<HTMLElement | null>(null);
const colorMode = useColorMode();

let renderSeq = 0;

function initMermaid() {
  const dark = colorMode.value === "dark";
  mermaid.initialize({
    startOnLoad: false,
    theme: dark ? "dark" : "default",
    themeVariables: {
      fontFamily: "var(--font-sans), system-ui, sans-serif",
      // Hex equivalents of the cobalt OKLCH ramp; Mermaid's color
      // parser (khroma) does not accept oklch().
      primaryColor: dark ? "#163b5c" : "#dbeafe",
      primaryTextColor: dark ? "#f1f5f9" : "#0f172a",
      primaryBorderColor: "#1f7ac4",
      lineColor: dark ? "#64748b" : "#475569",
      secondaryColor: dark ? "#1e293b" : "#f1f5f9",
      tertiaryColor: dark ? "#0f172a" : "#ffffff",
    },
    flowchart: {
      curve: "basis",
      htmlLabels: true,
      padding: 14,
    },
    // "loose" is required for htmlLabels: true (flowchart). Diagram
    // content is developer-authored Markdown, not user input.
    securityLevel: "loose",
  });
}

async function render() {
  if (!container.value) return;
  const currentSeq = ++renderSeq;
  const id = `mermaid-${Math.random().toString(36).slice(2, 10)}-${currentSeq}`;
  try {
    const { svg } = await mermaid.render(id, props.source);
    if (container.value && currentSeq === renderSeq) {
      container.value.innerHTML = svg;
    }
  } catch (err) {
    console.error("Mermaid render failed:", props.source, err);
    if (container.value && currentSeq === renderSeq) {
      container.value.innerHTML = "";
      const pre = document.createElement("pre");
      pre.className = "mermaid-error";
      pre.textContent = String(err);
      container.value.appendChild(pre);
    }
  }
}

async function reinitAndRender() {
  initMermaid();
  await render();
}

onMounted(reinitAndRender);
watch(() => colorMode.value, reinitAndRender);
watch(() => props.source, render);
</script>

<template>
  <div ref="container" class="mermaid-diagram" />
</template>

<style scoped>
.mermaid-diagram {
  display: flex;
  justify-content: center;
  margin-block: 1.5rem;
  padding: 1.25rem;
  border: 1px solid var(--ui-border);
  border-radius: 2px;
  background: var(--ui-bg-elevated);
  overflow-x: auto;
}
.mermaid-diagram :deep(svg) {
  max-width: 100%;
  height: auto;
}
.mermaid-diagram :deep(.mermaid-error) {
  font-family: var(--font-mono);
  font-size: 0.78rem;
  color: #c2410c;
  white-space: pre-wrap;
}
</style>
