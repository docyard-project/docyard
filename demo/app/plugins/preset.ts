/**
 * Applies the design preset named by the `?preset=` query to the page. A
 * server that sees the query applies it on the server and again on the client
 * before hydration, so the markup matches. A prerendered page cannot see the
 * query when it is built, so there the page hydrates with the default
 * preset's layout config, which its markup was made with, and the query's
 * layout applies right after hydration. The preset's styles apply at once.
 *
 * - The preset's `layout:` block goes into the app config. On the server the
 *   app config is a copy per request; on the client it starts from the same
 *   build-time values, so both sides end up with identical config.
 * - `?navigation=` (sidebar, tabs, or header) overrides the preset's choice of
 *   navigation mode, in the same app config.
 * - Its root variables go on the `<html>` element's style attribute, where
 *   they outrank the generated `:root` and `.dark` token rules.
 * - Its stylesheet goes twice: at the end of `<head>`, so the first paint of a
 *   long page already has the preset's layout (a copy only at the end of
 *   `<body>` arrives after the content is painted, and the column moves when
 *   it applies), and again at the end of `<body>`, after every stylesheet in
 *   the head, including the ones the development server appends later.
 * - The visitor's adjustments from the Theme page (see
 *   utils/themeAdjustments.ts) go on top of the preset's root variables and
 *   layout.
 */
import { presetFromQuery } from "../utils/designPresets";
import { navigationFromQuery } from "../utils/navigationQuery";
import {
  adjustmentVars,
  loadAdjustments,
  saveAdjustments,
  useThemeAdjustments,
} from "../utils/themeAdjustments";
import { designLayoutToAppConfig } from "../../../packages/docyard-theme/modules/runtime/utils/design-layout";

type Config = Record<string, unknown>;

const isObject = (value: unknown): value is Config =>
  typeof value === "object" && value !== null && !Array.isArray(value);

/** Every key of `a` and `b`, as one object shape, with `true` as the leaves. */
function shapeOf(a: Config, b: Config): Config {
  const out: Config = {};
  for (const key of new Set([...Object.keys(a), ...Object.keys(b)])) {
    const left = a[key];
    const right = b[key];
    out[key] =
      isObject(left) || isObject(right)
        ? shapeOf(isObject(left) ? left : {}, isObject(right) ? right : {})
        : true;
  }
  return out;
}

/** The values `config` holds now for the keys that `shape` names. */
function valuesFor(shape: Config, config: unknown): Config {
  const out: Config = {};
  for (const [key, inner] of Object.entries(shape)) {
    const value = isObject(config) ? config[key] : undefined;
    if (isObject(inner)) out[key] = valuesFor(inner, value);
    else if (value !== undefined) out[key] = JSON.parse(JSON.stringify(value));
  }
  return out;
}

export default defineNuxtPlugin((nuxtApp) => {
  const params = useRequestURL().searchParams;
  const preset = presetFromQuery(params);
  const navigation = navigationFromQuery(params);
  // A prerendered page was made without this query, with the default preset;
  // its first client render has to match that markup.
  const prerendered = import.meta.client && !!nuxtApp.payload.prerenderedAt;
  const first = prerendered ? presetFromQuery(new URLSearchParams()) : preset;

  const apply = (chosen: typeof preset, mode: typeof navigation) => {
    // Set, not just initialized: on a prerendered (static) site the payload
    // carries the preset the page was generated with, not the one in the URL.
    useState("docyard-demo-preset").value = chosen.name;
    updateAppConfig(chosen.layout);
    if (mode) updateAppConfig({ header: { navigation: mode } });
  };

  const appConfig = useAppConfig();
  const touched = shapeOf(first.layout, preset.layout);
  touched.header = shapeOf(isObject(touched.header) ? touched.header : {}, {
    navigation: true,
  });
  const before = valuesFor(touched, appConfig);

  apply(first, prerendered ? null : navigation);

  // The query's preset and navigation mode take over once the page is
  // hydrated: first the values the config held before the default preset,
  // then the chosen ones. Suspense resolving marks the end of hydration;
  // "app:mounted" fires when mounting starts, while async pages still hydrate.
  if (prerendered && (preset !== first || navigation)) {
    nuxtApp.hooks.hookOnce("app:suspense:resolve", () =>
      nuxtApp.runWithContext(() => {
        updateAppConfig(before);
        apply(preset, navigation);
      }),
    );
  }

  // The visitor's own adjustments from the Theme page, kept in the browser.
  // They load after hydration, since the server never knows them, and from
  // then on follow every change made on that page.
  const adjust = useThemeAdjustments();
  if (import.meta.client) {
    nuxtApp.hooks.hookOnce("app:suspense:resolve", () =>
      nuxtApp.runWithContext(() => {
        const stored = loadAdjustments();
        if (stored) {
          adjust.value = stored;
          updateAppConfig(designLayoutToAppConfig(stored.layout));
        }
        watch(adjust, (value) => saveAdjustments(value), { deep: true });
      }),
    );
  }

  useHead({
    htmlAttrs: {
      "data-preset": preset.name,
      style: computed(() =>
        Object.entries({
          ...preset.rootVars,
          ...adjustmentVars(adjust.value, preset.spec),
        })
          .map(([prop, value]) => `${prop}: ${value}`)
          .join("; "),
      ),
    },
    link: computed(() => [
      ...(preset.fontLink
        ? [{ key: "preset-fonts", rel: "stylesheet", href: preset.fontLink }]
        : []),
      ...adjust.value.fontLinks.map((href, index) => ({
        key: `adjusted-fonts-${index}`,
        rel: "stylesheet",
        href,
      })),
    ]),
    style: [
      {
        key: "preset-styles-head",
        textContent: preset.extraCss,
        tagPriority: "low",
      },
      {
        key: "preset-styles",
        textContent: preset.extraCss,
        tagPosition: "bodyClose",
      },
    ],
  });
});
