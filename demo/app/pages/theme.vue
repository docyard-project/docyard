<script setup lang="ts">
/**
 * Theme page: adjust the selected preset and see the result on real
 * components. Every control changes one token of the design file (a color
 * hue, a Nuxt UI theme variable, a font, a layout option); the adjustments
 * apply to the whole site, are kept in this browser, and can be copied as a
 * DESIGN.md that extends the preset.
 */
import { designLayoutToAppConfig } from "../../../packages/docyard-theme/modules/runtime/utils/design-layout";
import { PRESETS, presetFromQuery } from "../utils/designPresets";
import {
  ACCENT_SLOTS,
  NAV_ALIGNMENTS,
  STATUS_SLOTS,
  UI_COLOR_NAMES,
  adjustmentDesign,
  emptyAdjustments,
  hasAdjustments,
  saveAdjustments,
  useThemeAdjustments,
  type FontRole,
  type HueSlot,
  type UiName,
} from "../utils/themeAdjustments";

definePageMeta({ layout: "docs" });
useHead({ title: "Theme" });

const preset = presetFromQuery(useRequestURL().searchParams);
const adjust = useThemeAdjustments();
const appConfig = useAppConfig();
const colorMode = useColorMode();
const mode = computed<"light" | "dark">(() =>
  colorMode.value === "dark" ? "dark" : "light",
);

// Colors: one hue per ramp, and one multiplier for every ramp's chroma.
const DEFAULT_HUES: Record<HueSlot, number> = {
  primary: 155,
  secondary: 225,
  tertiary: 75,
  quaternary: 333,
  info: 245,
  success: 170,
  warning: 80,
  error: 25,
};
function presetHue(slot: HueSlot): number {
  const colors = preset.spec.colors;
  const own = (STATUS_SLOTS as readonly string[]).includes(slot)
    ? colors?.status?.[slot]
    : (colors?.[slot] as { docyardHue?: number } | undefined);
  return own?.docyardHue ?? DEFAULT_HUES[slot];
}
const hue = (slot: HueSlot) => adjust.value.hues[slot] ?? presetHue(slot);
function setHue(slot: HueSlot, value: number | undefined) {
  if (value === undefined) return;
  adjust.value.hues[slot] = value;
}
const chroma = computed({
  get: () => adjust.value.chroma ?? preset.spec.colors?.chromaScale ?? 1,
  set: (value: number) => (adjust.value.chroma = value),
});

// Sizes, in rem.
function remOf(name: UiName, fallback: number): number {
  const value = adjust.value.ui[name] ?? preset.spec.ui?.[name];
  const number = typeof value === "string" ? Number.parseFloat(value) : NaN;
  return Number.isFinite(number) ? number : fallback;
}
const radius = computed({
  get: () => remOf("radius", 0.375),
  set: (value: number) => (adjust.value.ui.radius = `${value}rem`),
});
const headerHeight = computed({
  get: () => remOf("header-height", 4),
  set: (value: number) => (adjust.value.ui["header-height"] = `${value}rem`),
});
const containerItems = ["100%", "96rem", "80rem", "72rem"];
const container = computed({
  get: () =>
    (adjust.value.ui.container as string | undefined) ??
    (preset.spec.ui?.container as string | undefined) ??
    "100%",
  set: (value: string) => (adjust.value.ui.container = value),
});

// Surface, text, and border colors. A value may be any CSS color (the
// presets use ramps and color-mix), so the picker shows the color the
// browser resolves it to in the current color mode.
const resolved = ref<Record<string, string>>({});
function resolveColors() {
  const probe = document.createElement("span");
  probe.style.display = "none";
  document.body.append(probe);
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 1;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  const out: Record<string, string> = {};
  for (const name of UI_COLOR_NAMES) {
    probe.style.color = `var(--ui-${name})`;
    if (!context) continue;
    context.clearRect(0, 0, 1, 1);
    context.fillStyle = getComputedStyle(probe).color;
    context.fillRect(0, 0, 1, 1);
    const [r, g, b] = context.getImageData(0, 0, 1, 1).data;
    out[name] =
      `#${[r, g, b].map((part) => (part ?? 0).toString(16).padStart(2, "0")).join("")}`;
  }
  probe.remove();
  resolved.value = out;
}
onMounted(() => {
  resolveColors();
  // The variables change one frame after the state that sets them.
  watch(
    [adjust, mode],
    () => requestAnimationFrame(() => requestAnimationFrame(resolveColors)),
    { deep: true },
  );
});
function setUiColor(name: UiName, value: string | undefined) {
  if (!value) return;
  const current = adjust.value.ui[name];
  adjust.value.ui[name] = {
    ...(typeof current === "object" ? current : {}),
    [mode.value]: value,
  };
}
const SEMANTIC = [
  "primary",
  "secondary",
  "tertiary",
  "quaternary",
  "success",
  "info",
  "warning",
  "error",
];
const colorGroups = [
  { title: "Text", names: UI_COLOR_NAMES.filter((n) => n.startsWith("text")) },
  {
    title: "Background",
    names: UI_COLOR_NAMES.filter((n) => n.startsWith("bg")),
  },
  {
    title: "Border",
    names: UI_COLOR_NAMES.filter((n) => n.startsWith("border")),
  },
  {
    title: "Semantic",
    names: UI_COLOR_NAMES.filter((n) => SEMANTIC.includes(n)),
  },
];

// Fonts: every stack a preset declares, each with that preset's stylesheet.
const firstFamily = (stack: string) =>
  stack
    .split(",")[0]!
    .trim()
    .replace(/^["']|["']$/g, "");
function fontItems(role: FontRole) {
  const seen = new Map<
    string,
    { label: string; value: string; link: string }
  >();
  for (const candidate of PRESETS) {
    const stack = candidate.spec.typography?.fonts?.[role];
    if (stack && !seen.has(stack))
      seen.set(stack, {
        label: firstFamily(stack),
        value: stack,
        link: candidate.fontLink,
      });
  }
  return [...seen.values()].sort((a, b) => a.label.localeCompare(b.label));
}
const FONT_ROLES: { role: FontRole; label: string; cssVar: string }[] = [
  { role: "display", label: "Headings", cssVar: "--font-display" },
  { role: "body", label: "Body", cssVar: "--font-sans" },
  { role: "mono", label: "Code", cssVar: "--font-mono" },
];
const fontOptions = Object.fromEntries(
  FONT_ROLES.map(({ role }) => [role, fontItems(role)]),
) as Record<FontRole, ReturnType<typeof fontItems>>;
const fontOf = (role: FontRole) =>
  adjust.value.fonts[role] ?? preset.spec.typography?.fonts?.[role] ?? "";
function setFont(role: FontRole, stack: string) {
  adjust.value.fonts[role] = stack;
  const links = new Set<string>();
  for (const { role: each } of FONT_ROLES) {
    const chosen = adjust.value.fonts[each];
    const link = fontOptions[each].find((item) => item.value === chosen)?.link;
    if (link && link !== preset.fontLink) links.add(link);
  }
  adjust.value.fontLinks = [...links];
}

// Layout: the options of the design file's `layout:` block.
const alignItems = [
  { label: "Left", value: NAV_ALIGNMENTS[0] },
  { label: "Center", value: NAV_ALIGNMENTS[1] },
  { label: "Right", value: NAV_ALIGNMENTS[2] },
];
const navAlign = computed({
  get: () => adjust.value.navAlign ?? "flex-start",
  set: (value: (typeof NAV_ALIGNMENTS)[number]) =>
    (adjust.value.navAlign = value),
});
function applyLayout() {
  updateAppConfig(designLayoutToAppConfig(adjust.value.layout));
}
const navigation = computed({
  get: () => (appConfig.header?.navigation as string) ?? "sidebar",
  set: (value: string) => {
    adjust.value.layout.navigation = value as "sidebar" | "tabs" | "header";
    applyLayout();
  },
});
const breadcrumbs = computed({
  get: () => (appConfig.docyard?.breadcrumbs as string) ?? "none",
  set: (value: string) => {
    adjust.value.layout.breadcrumbs = value as "none" | "inline" | "bar";
    applyLayout();
  },
});
const searchStyle = computed({
  get: () => (appConfig.header?.searchStyle as string) ?? "auto",
  set: (value: string) => {
    adjust.value.layout.search = {
      ...adjust.value.layout.search,
      style: value as "auto" | "field" | "button",
    };
    applyLayout();
  },
});
const searchPlacement = computed({
  get: () => (appConfig.header?.searchPlacement as string) ?? "header",
  set: (value: string) => {
    adjust.value.layout.search = {
      ...adjust.value.layout.search,
      placement: value as "header" | "sidebar",
    };
    applyLayout();
  },
});
const tocPlacement = computed({
  get: () => (appConfig.toc?.placement as string) ?? "rail",
  set: (value: string) => {
    adjust.value.layout.toc = {
      ...adjust.value.layout.toc,
      placement: value as "rail" | "sidebar",
    };
    applyLayout();
  },
});
const sidebarFilter = computed({
  get: () => !!appConfig.header?.sidebarFilter,
  set: (value: boolean) => {
    adjust.value.layout.sidebar = {
      ...adjust.value.layout.sidebar,
      filter: value,
    };
    applyLayout();
  },
});
const sidebarTitle = computed({
  get: () => {
    const value = appConfig.header?.sidebarTitle;
    return value === true ? "section" : value || "none";
  },
  set: (value: string) => {
    adjust.value.layout.sidebar = {
      ...adjust.value.layout.sidebar,
      title: value === "none" ? false : (value as "section" | "site"),
    };
    applyLayout();
  },
});

// The result as a design file.
const design = computed(() =>
  adjustmentDesign(adjust.value, preset.name, preset.spec),
);
const changed = computed(() => hasAdjustments(adjust.value));
const copied = ref(false);
async function copyDesign() {
  await navigator.clipboard.writeText(design.value.design);
  copied.value = true;
  setTimeout(() => (copied.value = false), 2000);
}
// A removed layout option has to give way to the preset's own value again,
// which the page load applies.
function reset() {
  adjust.value = emptyAdjustments();
  saveAdjustments(adjust.value);
  window.location.reload();
}

const BUTTON_COLORS = [
  "primary",
  "secondary",
  "tertiary",
  "quaternary",
  "success",
  "info",
  "warning",
  "error",
  "neutral",
] as const;
const BUTTON_VARIANTS = [
  "solid",
  "outline",
  "soft",
  "subtle",
  "ghost",
] as const;
const previewTabs = [
  { label: "Overview", icon: "i-lucide-layout-dashboard", slot: "overview" },
  { label: "Settings", icon: "i-lucide-settings", slot: "settings" },
];
const previewSwitch = ref(true);
const previewCheck = ref(true);
const previewSlider = ref(40);
const previewRadio = ref("monthly");
</script>

<template>
  <div class="theme-page dy-column dy-column--wide">
    <DocsPageHeader
      title="Theme"
      description="Adjust the selected preset. Changes apply to every page of this site in this browser, and can be copied as a design file."
    />

    <ClientOnly>
      <div class="theme-toolbar">
        <UBadge color="neutral" variant="subtle">
          Preset: {{ preset.label }}
        </UBadge>
        <UBadge v-if="changed" color="primary" variant="subtle"
          >Adjusted</UBadge
        >
        <span class="theme-toolbar-space" />
        <UColorModeButton />
        <UButton
          color="neutral"
          variant="outline"
          icon="i-lucide-rotate-ccw"
          :disabled="!changed"
          @click="reset"
        >
          Reset
        </UButton>
      </div>

      <div class="theme-grid">
        <div class="theme-controls">
          <section class="theme-section">
            <h2>Colors</h2>
            <p class="theme-hint">
              Each color is a ramp generated from one hue
              (<code>colors.&lt;name&gt;.docyardHue</code>).
            </p>
            <div
              v-for="slot in [...ACCENT_SLOTS, ...STATUS_SLOTS]"
              :key="slot"
              class="theme-row"
            >
              <span
                class="theme-swatch"
                :style="{ background: `var(--ui-${slot})` }"
              />
              <span class="theme-label">{{ slot }}</span>
              <USlider
                :model-value="hue(slot)"
                :min="0"
                :max="360"
                :aria-label="`${slot} hue`"
                class="theme-slider"
                @update:model-value="setHue(slot, $event as number)"
              />
              <span class="theme-value">{{ hue(slot) }}°</span>
            </div>
            <div class="theme-row">
              <span class="theme-swatch theme-swatch--none" />
              <span class="theme-label">chroma</span>
              <USlider
                v-model="chroma"
                :min="0"
                :max="1.5"
                :step="0.05"
                aria-label="Chroma scale"
                class="theme-slider"
              />
              <span class="theme-value">{{ chroma.toFixed(2) }}</span>
            </div>
          </section>

          <section class="theme-section">
            <h2>Shape and size</h2>
            <p class="theme-hint">
              Nuxt UI variables set under <code>ui:</code>.
            </p>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">radius</span>
              <USlider
                v-model="radius"
                :min="0"
                :max="1.5"
                :step="0.0625"
                aria-label="Radius"
                class="theme-slider"
              />
              <span class="theme-value">{{ radius }}rem</span>
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">header-height</span>
              <USlider
                v-model="headerHeight"
                :min="3"
                :max="6"
                :step="0.25"
                aria-label="Header height"
                class="theme-slider"
              />
              <span class="theme-value">{{ headerHeight }}rem</span>
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">container</span>
              <USelect
                v-model="container"
                :items="containerItems"
                aria-label="Container width"
                class="theme-select"
              />
            </div>
          </section>

          <section class="theme-section">
            <h2>Surface, text, and border colors</h2>
            <p class="theme-hint">
              Nuxt UI variables set under <code>ui:</code>, for the
              {{ mode }} color mode. Switch the color mode to edit the other
              set.
            </p>
            <div v-for="group in colorGroups" :key="group.title">
              <h3>{{ group.title }}</h3>
              <div class="theme-colors">
                <UPopover v-for="name in group.names" :key="name">
                  <UButton
                    color="neutral"
                    variant="outline"
                    size="sm"
                    class="theme-color"
                  >
                    <span
                      class="theme-swatch"
                      :style="{ background: `var(--ui-${name})` }"
                    />
                    {{ name }}
                  </UButton>
                  <template #content>
                    <UColorPicker
                      :model-value="resolved[name]"
                      class="p-2"
                      @update:model-value="setUiColor(name, $event)"
                    />
                  </template>
                </UPopover>
              </div>
            </div>
          </section>

          <section class="theme-section">
            <h2>Fonts</h2>
            <p class="theme-hint">
              <code>typography.fonts</code>, from the stacks the presets use.
            </p>
            <div v-for="item in FONT_ROLES" :key="item.role" class="theme-row">
              <span class="theme-label theme-label--wide">{{
                item.label
              }}</span>
              <USelect
                :model-value="fontOf(item.role)"
                :items="fontOptions[item.role]"
                :aria-label="`${item.label} font`"
                class="theme-select"
                @update:model-value="setFont(item.role, $event as string)"
              />
            </div>
          </section>

          <section class="theme-section">
            <h2>Layout</h2>
            <p class="theme-hint">
              The <code>layout:</code> block, and the header menu's alignment
              (<code>--dy-header-nav-align</code>).
            </p>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">navigation</span>
              <USelect
                v-model="navigation"
                :items="['sidebar', 'tabs', 'header']"
                aria-label="Navigation"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">menu alignment</span>
              <USelect
                v-model="navAlign"
                :items="alignItems"
                aria-label="Header menu alignment"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">breadcrumbs</span>
              <USelect
                v-model="breadcrumbs"
                :items="['none', 'inline', 'bar']"
                aria-label="Breadcrumbs"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">search.style</span>
              <USelect
                v-model="searchStyle"
                :items="['auto', 'field', 'button']"
                aria-label="Search style"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide"
                >search.placement</span
              >
              <USelect
                v-model="searchPlacement"
                :items="['header', 'sidebar']"
                aria-label="Search placement"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">sidebar.title</span>
              <USelect
                v-model="sidebarTitle"
                :items="['none', 'section', 'site']"
                aria-label="Sidebar title"
                class="theme-select"
              />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">sidebar.filter</span>
              <USwitch v-model="sidebarFilter" aria-label="Sidebar filter" />
            </div>
            <div class="theme-row">
              <span class="theme-label theme-label--wide">toc.placement</span>
              <USelect
                v-model="tocPlacement"
                :items="['rail', 'sidebar']"
                aria-label="Table of contents placement"
                class="theme-select"
              />
            </div>
          </section>
        </div>

        <div class="theme-preview">
          <section class="theme-section">
            <h2>Preview</h2>
            <div class="theme-buttons">
              <template v-for="variant in BUTTON_VARIANTS" :key="variant">
                <UButton
                  v-for="color in BUTTON_COLORS"
                  :key="color"
                  :color="color"
                  :variant="variant"
                  size="sm"
                >
                  {{ color }}
                </UButton>
              </template>
            </div>

            <div class="theme-stack">
              <UAlert
                title="Heads up"
                description="An alert takes the primary color and the radius."
                icon="i-lucide-info"
                color="primary"
                variant="subtle"
              />
              <UAlert
                title="Something failed"
                description="The error color, on the same surface."
                icon="i-lucide-triangle-alert"
                color="error"
                variant="soft"
              />
            </div>

            <UCard class="theme-card">
              <template #header>
                <div class="theme-card-head">
                  <span class="theme-card-title">Project settings</span>
                  <UBadge color="success" variant="subtle">Active</UBadge>
                </div>
              </template>
              <div class="theme-form">
                <UFormField label="Name" help="Shown in the header.">
                  <UInput model-value="Docyard Demo" class="w-full" />
                </UFormField>
                <UFormField label="Plan">
                  <URadioGroup
                    v-model="previewRadio"
                    orientation="horizontal"
                    :items="[
                      { label: 'Monthly', value: 'monthly' },
                      { label: 'Yearly', value: 'yearly' },
                    ]"
                  />
                </UFormField>
                <UFormField label="Sampling">
                  <USlider v-model="previewSlider" />
                </UFormField>
                <div class="theme-inline">
                  <USwitch v-model="previewSwitch" label="Notifications" />
                  <UCheckbox v-model="previewCheck" label="Remember me" />
                </div>
                <UProgress :model-value="previewSlider" />
              </div>
              <template #footer>
                <div class="theme-inline">
                  <UButton>Save</UButton>
                  <UButton color="neutral" variant="ghost">Cancel</UButton>
                  <span class="theme-toolbar-space" />
                  <UKbd value="meta" /><UKbd value="S" />
                </div>
              </template>
            </UCard>

            <UTabs :items="previewTabs" class="theme-tabs">
              <template #overview>
                <div class="docs-prose">
                  <h3>A heading in the display face</h3>
                  <p>
                    Running text in the body face, with a
                    <a href="#" class="text-primary">link</a>,
                    <strong>strong text</strong>, and
                    <code>inline_code()</code>. Muted text uses
                    <span style="color: var(--ui-text-muted)">text-muted</span>
                    and dimmed text
                    <span style="color: var(--ui-text-dimmed)">text-dimmed</span
                    >.
                  </p>
                </div>
              </template>
              <template #settings>
                <div class="theme-surfaces">
                  <span style="background: var(--ui-bg)">bg</span>
                  <span style="background: var(--ui-bg-muted)">bg-muted</span>
                  <span style="background: var(--ui-bg-elevated)">
                    bg-elevated
                  </span>
                  <span style="background: var(--ui-bg-accented)">
                    bg-accented
                  </span>
                </div>
              </template>
            </UTabs>
          </section>

          <section class="theme-section">
            <div class="theme-card-head">
              <h2>Design file</h2>
              <UButton
                color="neutral"
                variant="outline"
                size="sm"
                :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
                @click="copyDesign"
              >
                {{ copied ? "Copied" : "Copy" }}
              </UButton>
            </div>
            <p class="theme-hint">
              Save as <code>DESIGN.md</code> in the project root.
            </p>
            <pre class="theme-code">{{ design.design }}</pre>
            <template v-if="design.css">
              <p class="theme-hint">And as <code>extra.css</code> beside it:</p>
              <pre class="theme-code">{{ design.css }}</pre>
            </template>
          </section>
        </div>
      </div>
    </ClientOnly>
  </div>
</template>

<style scoped>
.theme-page {
  padding-bottom: 2rem;
}
.theme-toolbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}
.theme-toolbar-space {
  flex: 1;
}
.theme-grid {
  display: grid;
  gap: 2rem;
  grid-template-columns: minmax(0, 1fr);
}
@media (min-width: 1280px) {
  .theme-grid {
    grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
    align-items: start;
  }
}
.theme-section {
  margin-bottom: 2rem;
}
.theme-section h2 {
  margin: 0 0 0.25rem;
  font-family: var(--font-display);
  font-size: 1.25rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.theme-section h3 {
  margin: 1rem 0 0.5rem;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.theme-hint {
  margin: 0 0 0.75rem;
  font-size: 0.875rem;
  color: var(--ui-text-muted);
}
.theme-hint code {
  font-family: var(--font-mono);
  font-size: 0.8125rem;
}
.theme-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 2.25rem;
}
.theme-label {
  flex: 0 0 5.5rem;
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--ui-text);
}
.theme-label--wide {
  flex-basis: 9rem;
}
.theme-slider {
  flex: 1 1 auto;
}
.theme-select {
  flex: 1 1 auto;
  min-width: 0;
}
.theme-value {
  flex: 0 0 4.5rem;
  text-align: end;
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  font-variant-numeric: tabular-nums;
  color: var(--ui-text-muted);
}
.theme-swatch {
  flex: none;
  width: 1rem;
  height: 1rem;
  border-radius: 9999px;
  box-shadow: inset 0 0 0 1px var(--ui-border-accented);
}
.theme-swatch--none {
  visibility: hidden;
}
.theme-colors {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.theme-color {
  font-family: var(--font-mono);
  font-weight: 400;
}
.theme-buttons {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(5.75rem, 1fr));
  gap: 0.5rem;
  margin: 0.75rem 0 1.25rem;
}
.theme-buttons > * {
  justify-content: center;
}
.theme-stack {
  display: grid;
  gap: 0.75rem;
  margin-bottom: 1.25rem;
}
.theme-card {
  margin-bottom: 1.25rem;
}
.theme-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}
.theme-card-head h2 {
  margin: 0;
}
.theme-card-title {
  font-weight: 600;
  color: var(--ui-text-highlighted);
}
.theme-form {
  display: grid;
  gap: 1rem;
}
.theme-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem 1.25rem;
}
.theme-tabs {
  margin-bottom: 0.5rem;
}
.theme-surfaces {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
  gap: 0.5rem;
}
.theme-surfaces > span {
  padding: 1rem 0.75rem;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius);
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--ui-text);
}
.theme-code {
  margin: 0 0 0.75rem;
  padding: 0.875rem 1rem;
  overflow-x: auto;
  border: 1px solid var(--ui-border);
  border-radius: var(--ui-radius);
  background: var(--ui-bg-muted);
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  line-height: 1.5;
  color: var(--ui-text);
}
</style>
