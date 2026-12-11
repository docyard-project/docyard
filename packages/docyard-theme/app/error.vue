<script setup lang="ts">
import type { NuxtError } from "#app";
import { MAIN_CONTENT_ID } from "./utils/landmarks";

const props = defineProps<{
  error: NuxtError;
}>();

const isNotFound = computed(() => props.error?.statusCode === 404);

const appConfig = useAppConfig();
const siteName =
  appConfig.seo?.siteName || appConfig.docyard?.name || "Documentation";

useHead({
  htmlAttrs: { lang: "en" },
  titleTemplate: (title) => (title ? `${title} · ${siteName}` : siteName),
});
useSeoMeta({
  title: isNotFound.value
    ? "Page not found"
    : `${props.error?.statusCode ?? "Error"} · ${props.error?.statusMessage ?? "Something went wrong"}`,
});

// A missing page renders inside the normal site shell (header, sidebar,
// footer), so this page provides the navigation tree that app.vue provides
// for regular pages. The query tolerates a failing content layer, leaving
// the navigation empty instead of breaking the error page. Other errors keep
// the self-contained fallback below, which depends on nothing but the UI kit.
const navigation = await useSiteNavigation({ tolerateErrors: true });
provide("navigation", navigation);

const handleClearError = () => clearError({ redirect: "/" });
</script>

<template>
  <UApp>
    <template v-if="isNotFound">
      <AppSkipLink />
      <NuxtLoadingIndicator color="var(--ui-primary)" />

      <AppHeader />

      <UMain :id="MAIN_CONTENT_ID" tabindex="-1">
        <NuxtLayout>
          <!-- Same wrappers as a content page, so the title sits where every
               other page title sits. -->
          <div class="dy-page-design-scope">
            <div>
              <DocsPageHeader
                title="Page not found"
                description="The page you are looking for does not exist or has moved."
                section="404"
              >
                <template #links>
                  <UButton
                    icon="i-lucide-arrow-left"
                    label="Back to home"
                    @click="handleClearError"
                  />
                </template>
              </DocsPageHeader>
            </div>
          </div>
        </NuxtLayout>
      </UMain>

      <AppFooter />
    </template>

    <main
      v-else
      class="min-h-screen flex flex-col items-center justify-center gap-6 px-6 text-center"
    >
      <p class="font-mono text-7xl font-bold text-primary">
        {{ error?.statusCode ?? "500" }}
      </p>
      <h1 class="text-2xl font-semibold">
        {{ error?.statusMessage || "Something went wrong" }}
      </h1>
      <p class="text-muted max-w-md">
        An unexpected error occurred while rendering this page.
      </p>
      <UButton size="lg" @click="handleClearError">Back to home</UButton>
    </main>
  </UApp>
</template>
