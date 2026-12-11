<script setup lang="ts">
import type {
  DocyardHttp,
  DocyardRef,
  DocyardSecurityScheme,
} from "../types/docyard-api";
import { describeSecurityScheme } from "../utils/openApiSummary";

// The parts of an OpenAPI operation that only it has: the request body, the
// responses, and the authentication it accepts.
const props = defineProps<{
  http: DocyardHttp;
  part: "request" | "responses" | "security";
  schemes?: DocyardSecurityScheme[];
  refs?: DocyardRef[];
}>();

function scheme(name: string) {
  return props.schemes?.find((s) => s.name === name);
}
function tone(status: string): "primary" | "warning" | "neutral" {
  if (status.startsWith("2")) return "primary";
  if (status.startsWith("4") || status.startsWith("5")) return "warning";
  return "neutral";
}
</script>

<template>
  <div v-if="part === 'request' && http.request" class="api-http">
    <p v-if="http.request.required" class="api-http-note">
      <ApiBadge label="required" tone="warning" />
    </p>
    <ApiMarkdown
      v-if="http.request.description"
      :text="http.request.description"
    />
    <template v-for="c in http.request.content ?? []" :key="c.mediaType">
      <p class="api-http-media">
        <ApiBadge :label="c.mediaType" />
        <ApiTypeText v-if="c.type" :text="c.type" :refs="refs" />
      </p>
      <ApiExamples v-if="c.examples?.length" :examples="c.examples" />
    </template>
  </div>

  <div
    v-else-if="part === 'responses' && http.responses?.length"
    class="api-http"
  >
    <section v-for="r in http.responses" :key="r.status" class="api-resp">
      <p class="api-resp-head">
        <ApiBadge :label="r.status" :tone="tone(r.status)" />
      </p>
      <ApiMarkdown v-if="r.description" :text="r.description" />
      <template v-for="c in r.content ?? []" :key="c.mediaType">
        <p class="api-http-media">
          <ApiBadge :label="c.mediaType" />
          <ApiTypeText v-if="c.type" :text="c.type" :refs="refs" />
        </p>
        <ApiExamples v-if="c.examples?.length" :examples="c.examples" />
      </template>
      <ApiParams
        v-if="r.headers?.length"
        :params="r.headers"
        :refs="refs"
        :label="`Headers of the ${r.status} response`"
      />
    </section>
  </div>

  <div
    v-else-if="part === 'security' && http.security?.length"
    class="api-http"
  >
    <p class="api-http-note">Any one of the following authorizes the call.</p>
    <ul class="api-auth">
      <li v-for="(alt, i) in http.security" :key="i">
        <span v-for="use in alt.schemes" :key="use.name" class="api-auth-use">
          <code>{{ use.name }}</code>
          <span v-if="scheme(use.name)" class="api-auth-kind">
            {{ describeSecurityScheme(scheme(use.name)!) }}
          </span>
          <span v-if="use.scopes?.length" class="api-auth-scopes">
            Scopes: <code v-for="s in use.scopes" :key="s">{{ s }}</code>
          </span>
        </span>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.api-http-note,
.api-http-media {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem 0.6rem;
  margin: 0.5rem 0;
  font-size: 0.92rem;
  color: var(--ui-text-muted);
}
.api-resp {
  margin-bottom: 1.25rem;
  padding-bottom: 0.5rem;
  border-bottom: 1px solid var(--ui-border-muted, var(--ui-border));
}
.api-resp-head {
  margin: 0 0 0.25rem;
}
.api-auth {
  margin: 0;
  padding: 0;
  list-style: none;
  max-width: none;
}
.api-auth > li {
  margin: 0.4rem 0;
  padding: 0;
  font-size: 0.95rem;
}
.api-auth > li::marker {
  content: "";
}
.api-auth-use {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.6rem;
  align-items: baseline;
}
.api-auth-use + .api-auth-use::before {
  content: "and";
  color: var(--ui-text-muted);
}
.api-auth-kind,
.api-auth-scopes {
  color: var(--ui-text-muted);
}
.api-auth code {
  font-family: var(--font-mono);
  font-size: 0.85em;
}
</style>
