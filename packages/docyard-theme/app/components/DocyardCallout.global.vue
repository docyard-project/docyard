<template>
  <!-- The collapsible variant mirrors UAlert's subtle markup: the text color
       class feeds the currentColor accent that callout CSS (theme and presets)
       paints with, and the data-slot hooks let preset title/body rules apply. -->
  <details
    v-if="collapsible"
    :open="collapse === 'false'"
    class="docyard-callout group my-4 rounded-lg ring ring-inset p-4"
    :class="[calloutStyle.ring, calloutStyle.text]"
    :data-dy-severity="severity"
    :data-callout-type="calloutType"
  >
    <summary
      class="cursor-pointer list-none flex items-center gap-2.5 [&::-webkit-details-marker]:hidden"
    >
      <UIcon :name="calloutStyle.icon" class="size-5 shrink-0" />
      <span data-slot="title" class="text-sm font-medium">{{
        effectiveTitle
      }}</span>
      <UIcon
        name="i-lucide-chevron-down"
        class="ms-auto size-4 shrink-0 transition-transform group-open:rotate-180"
        aria-hidden="true"
      />
    </summary>
    <div data-slot="description" class="mt-1 ps-7.5 text-sm opacity-90">
      <slot />
    </div>
  </details>
  <UAlert
    v-else
    :color="calloutStyle.color"
    :icon="calloutStyle.icon"
    :title="effectiveTitle"
    variant="subtle"
    class="docyard-callout my-4"
    :data-dy-severity="severity"
    :data-callout-type="calloutType"
  >
    <template #description>
      <slot />
    </template>
  </UAlert>
</template>

<script setup lang="ts">
const props = defineProps<{
  type?: string;
  title?: string;
  collapse?: string;
}>();

type AlertColor = "info" | "success" | "warning" | "error";

const STYLES: Record<
  string,
  { color: AlertColor; icon: string; ring: string; text: string }
> = {
  note: {
    color: "info",
    icon: "i-lucide-info",
    ring: "ring-info/25 bg-info/10",
    text: "text-info",
  },
  tip: {
    color: "success",
    icon: "i-lucide-lightbulb",
    ring: "ring-success/25 bg-success/10",
    text: "text-success",
  },
  warning: {
    color: "warning",
    icon: "i-lucide-triangle-alert",
    ring: "ring-warning/25 bg-warning/10",
    text: "text-warning",
  },
  important: {
    color: "error",
    icon: "i-lucide-circle-alert",
    ring: "ring-error/25 bg-error/10",
    text: "text-error",
  },
  caution: {
    color: "warning",
    icon: "i-lucide-octagon-alert",
    ring: "ring-warning/25 bg-warning/10",
    text: "text-warning",
  },
};

// The authored type, lowercased, exposed as data-callout-type so presets can
// style each kind (including types without a built-in style) by attribute.
const calloutType = computed(() => (props.type ?? "note").toLowerCase());

const calloutStyle = computed(
  () => STYLES[props.type ?? "note"] ?? STYLES.note!,
);

// Warning, important, and caution ask the reader to act; note and tip only
// inform. The callout CSS gives the strong group a heavier bar and title so
// the two groups differ in shape, not only in hue (a monochrome palette
// renders every status color as the same gray).
const severity = computed(() =>
  ["warning", "important", "caution"].includes(props.type ?? "")
    ? "strong"
    : "quiet",
);

// Quarto semantics: collapse="true" renders collapsed, collapse="false"
// renders expanded but collapsible; absent means a plain (static) callout.
const collapsible = computed(() => props.collapse !== undefined);

const effectiveTitle = computed(
  () =>
    props.title ??
    (props.type
      ? props.type.charAt(0).toUpperCase() + props.type.slice(1)
      : "Note"),
);
</script>
