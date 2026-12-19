<script setup lang="ts">
import type { DocyardFileMeta } from "../types/docyard-api";
import {
  describeSecurityScheme,
  schemeScopes,
  type OpenApiOverview,
} from "../utils/openApiSummary";

// The page of an OpenAPI file: a server-rendered summary (description,
// servers, authentication, and the operations grouped by tag, each linking to
// the viewer's own anchor) followed by the interactive viewer. The summary
// gives the page real content without JavaScript and for search engines; the
// operations list is also the page's way to reach an operation, since the
// viewer's own sidebar is hidden in favor of the site's.
//
// All Markdown on the page goes through ApiMarkdown, which draws the prose
// the API page parsed (see utils/apiMarkdown.ts); nothing here inserts text
// as HTML.
const props = defineProps<{
  fileMeta: DocyardFileMeta;
  /** Description and operations, built by the API page. */
  overview: OpenApiOverview | null;
  /** Where the raw spec is served, under the site's base path. */
  specUrl: string;
}>();

const NuxtLink = resolveComponent("NuxtLink");
const title = computed(() => props.fileMeta.title || props.fileMeta.name);
const servers = computed(() => props.fileMeta.servers ?? []);
const schemes = computed(() => props.fileMeta.securitySchemes ?? []);
// The viewer can send a request only to a declared server.
const canTest = computed(() => servers.value.length > 0);
const specVersion = computed(() => props.fileMeta.generator.toolVersion);
</script>

<template>
  <div class="dy-openapi dy-column dy-column--wide">
    <DocsPageHeader :title="title" section="API reference">
      <template #meta>
        <span v-if="fileMeta.version" class="dy-openapi-meta">
          Version {{ fileMeta.version }}
        </span>
        <span v-if="specVersion" class="dy-openapi-meta">
          OpenAPI {{ specVersion }}
        </span>
        <a :href="specUrl" class="dy-openapi-meta dy-openapi-spec-link">
          Raw spec
        </a>
      </template>
      <!-- The API page's controls, such as the version selector. -->
      <template v-if="$slots.links" #links>
        <slot name="links" />
      </template>
    </DocsPageHeader>

    <div class="dy-openapi-summary docs-prose">
      <ApiMarkdown v-if="overview?.description" :text="overview.description" />

      <template v-if="servers.length">
        <h2 id="servers">Servers</h2>
        <dl class="dy-openapi-list">
          <template v-for="server in servers" :key="server.url">
            <dt>
              <code>{{ server.url }}</code>
            </dt>
            <dd>{{ server.description }}</dd>
          </template>
        </dl>
      </template>

      <template v-if="schemes.length">
        <h2 id="authentication">Authentication</h2>
        <dl class="dy-openapi-list">
          <template v-for="scheme in schemes" :key="scheme.name">
            <dt>
              <code>{{ scheme.name }}</code>
            </dt>
            <dd>
              {{ describeSecurityScheme(scheme) }}
              <span
                v-if="schemeScopes(scheme).length"
                class="dy-openapi-scopes"
              >
                Scopes:
                <code v-for="scope in schemeScopes(scheme)" :key="scope">{{
                  scope
                }}</code>
              </span>
              <ApiMarkdown
                v-if="scheme.description"
                :text="scheme.description"
              />
            </dd>
          </template>
        </dl>
      </template>

      <template v-if="overview?.groups.length">
        <h2 id="operations">Operations</h2>
        <section
          v-for="group in overview.groups"
          :key="group.webhooks ? '#webhooks' : group.name"
          class="dy-openapi-group"
        >
          <h3 v-if="group.name" :id="group.anchor">{{ group.name }}</h3>
          <ApiMarkdown v-if="group.description" :text="group.description" />
          <ul class="dy-openapi-ops">
            <li v-for="op in group.operations" :id="op.anchor" :key="op.id">
              <component
                :is="op.webhook ? NuxtLink : 'a'"
                v-bind="op.webhook ? { to: op.href } : { href: `#${op.hash}` }"
                class="dy-openapi-op"
              >
                <span class="dy-openapi-method" :data-method="op.method">{{
                  op.method
                }}</span>
                <code class="dy-openapi-route">{{ op.route }}</code>
                <span v-if="op.webhook" class="dy-openapi-flag">webhook</span>
                <span v-if="op.deprecated" class="dy-openapi-flag"
                  >deprecated</span
                >
              </component>
              <span v-if="op.summary" class="dy-openapi-op-summary">
                <ApiMarkdown :text="op.summary" inline />
              </span>
              <span v-if="op.operationId" class="dy-openapi-op-id">{{
                op.operationId
              }}</span>
            </li>
          </ul>
        </section>
      </template>

      <!-- The API page's page actions. -->
      <slot name="actions" />
    </div>

    <section class="dy-openapi-viewer" aria-label="Interactive API reference">
      <ClientOnly>
        <LazyOpenApiEmbed :spec-url="specUrl" :test-request="canTest" />
        <template #fallback>
          <p class="dy-openapi-fallback">
            The interactive reference of {{ title }} loads in the browser. The
            operations above describe the API without it, and you can download
            the <a :href="specUrl">raw spec</a>.
          </p>
        </template>
      </ClientOnly>
    </section>
  </div>
</template>

<style>
/* The page has no "On this page" rail, so the shell must not keep its space
 * empty: the viewer takes the whole area. The reserve is a custom property the
 * shell and the presets read for the main area's end padding, so setting it
 * on the area itself works under every preset. */
@media (min-width: 1024px) {
  .dy-main:has(.dy-openapi) {
    --dy-rail-reserve: 0px;
  }
}

.dy-openapi {
  min-width: 0;
  max-width: 100%;
  overflow-x: clip;
}

.dy-openapi-meta {
  font-size: 0.875rem;
  color: var(--ui-text-muted);
}
.dy-openapi-meta + .dy-openapi-meta::before {
  content: "\00b7";
  margin-inline: 0.5rem;
}

.dy-openapi-summary {
  max-width: var(--dy-column-max);
  margin-bottom: 2rem;
}
.dy-openapi-list dt {
  margin-top: 0.75rem;
  overflow-wrap: anywhere;
}
.dy-openapi-list dd {
  margin: 0.125rem 0 0;
  color: var(--ui-text-toned);
}
.dy-openapi-scopes code {
  margin-inline-start: 0.375rem;
}

.dy-openapi-ops {
  margin: 0.5rem 0 0;
  padding: 0;
  list-style: none;
}
.dy-openapi-ops > li {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.25rem 0.75rem;
  padding-block: 0.375rem;
  border-bottom: 1px solid var(--ui-border-muted);
  scroll-margin-top: 5rem;
}
.dy-openapi-op {
  display: inline-flex;
  align-items: baseline;
  gap: 0.5rem;
  min-width: 0;
  color: inherit;
  text-decoration: none;
}
.dy-openapi-route {
  overflow-wrap: anywhere;
}
.dy-openapi-method {
  min-width: 3.5rem;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--ui-text-muted);
}
.dy-openapi-method[data-method="GET"] {
  color: var(--ui-info);
}
.dy-openapi-method[data-method="POST"] {
  color: var(--ui-success);
}
.dy-openapi-method[data-method="PUT"],
.dy-openapi-method[data-method="PATCH"] {
  color: var(--ui-warning);
}
.dy-openapi-method[data-method="DELETE"] {
  color: var(--ui-error);
}
.dy-openapi-flag,
.dy-openapi-op-id {
  font-size: 0.75rem;
  color: var(--ui-text-dimmed);
}
.dy-openapi-op-summary {
  color: var(--ui-text-toned);
}

.dy-openapi-fallback {
  color: var(--ui-text-muted);
}

/* Site tokens drive the viewer's colors, fonts, and radii, so it follows the
 * site's color mode and design preset (the tokens change with both) and
 * needs no bundled theme. Its own sidebar is off; the zero width keeps its
 * layout from reserving a rail, and the sticky offset is the site header. */
.dy-openapi-viewer {
  min-width: 0;
  --scalar-sidebar-width: 0px;
  --scalar-custom-header-height: var(--ui-header-height, 0px);
  --scalar-font: var(--font-sans);
  --scalar-font-code: var(--font-mono);
  --scalar-radius: var(--ui-radius);
  --scalar-radius-lg: calc(var(--ui-radius) * 1.5);
  --scalar-radius-xl: calc(var(--ui-radius) * 2);
  --scalar-background-1: var(--ui-bg);
  --scalar-background-2: var(--ui-bg-muted);
  --scalar-background-3: var(--ui-bg-elevated);
  --scalar-background-accent: color-mix(
    in oklab,
    var(--ui-primary) 12%,
    transparent
  );
  --scalar-color-1: var(--ui-text-highlighted);
  --scalar-color-2: var(--ui-text-toned);
  --scalar-color-3: var(--ui-text-muted);
  --scalar-color-accent: var(--ui-primary);
  --scalar-border-color: var(--ui-border);
  --scalar-link-color: var(--ui-primary);
  --scalar-link-color-hover: var(--ui-primary);
  --scalar-button-1: var(--ui-primary);
  --scalar-button-1-hover: color-mix(in oklab, var(--ui-primary) 85%, black);
  --scalar-button-1-color: var(--ui-bg);
  --scalar-color-green: var(--ui-success);
  --scalar-color-red: var(--ui-error);
  --scalar-color-orange: var(--ui-warning);
  --scalar-color-yellow: var(--ui-warning);
  --scalar-color-blue: var(--ui-info);
  --scalar-color-purple: var(--ui-secondary);
}
</style>
