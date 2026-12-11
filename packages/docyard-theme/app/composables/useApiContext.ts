import { computed, inject, provide, toValue } from "vue";
import type { ComputedRef, InjectionKey, MaybeRefOrGetter } from "vue";
import type { DocyardLanguage } from "../types/docyard-api";
import type { MdcRoot } from "../utils/apiMarkdown";
import type { ApiMount } from "../utils/apiRoute";

/** What the parts of an API page share: whose page it is and its parsed prose. */
export interface ApiContext {
  /** Where the page's API lives: its name, version, and site version. */
  mount: ApiMount;
  language: DocyardLanguage;
  /** Parsed Markdown of the page, by `proseKey` of its source text. */
  prose: Record<string, MdcRoot>;
}

const API_CONTEXT: InjectionKey<ComputedRef<ApiContext>> =
  Symbol("dy-api-context");

/** Called by the API page; its descendants read the context with `useApiContext`. */
export function provideApiContext(context: MaybeRefOrGetter<ApiContext>) {
  provide(
    API_CONTEXT,
    computed(() => toValue(context)),
  );
}

export function useApiContext(): ComputedRef<ApiContext> {
  const context = inject(API_CONTEXT);
  if (!context)
    throw new Error("API components must be used inside an API page");
  return context;
}
