<script setup lang="ts">
/**
 * One license on the license page the command writes. A card names the
 * license, opens the license text in a large modal with copy and download
 * buttons, and links the license file in the repository when the project has
 * one. A license without a file (a documentation license) links its canonical
 * text instead.
 *
 * The text arrives base64-encoded, so quotes and line breaks in the license
 * survive the trip through the Markdown source.
 */
import { decodeBase64Utf8 } from "../utils/base64Text";
import { webLink } from "../utils/licenseCard";

const props = defineProps<{
  /** The display name of the license. */
  title: string;
  /** The name the download is saved under. */
  file?: string;
  /** The license text, base64-encoded UTF-8. */
  text?: string;
  /** The canonical text of the license. */
  link?: string;
  /** The license file in the repository. */
  repo?: string;
}>();

const content = computed(() =>
  props.text ? decodeBase64Utf8(props.text) : "",
);
const safeLink = computed(() => webLink(props.link));
const safeRepo = computed(() => webLink(props.repo));
const download = computed(
  () => `data:text/plain;charset=utf-8;base64,${props.text ?? ""}`,
);

const copied = ref(false);
async function copy() {
  try {
    await navigator.clipboard.writeText(content.value);
    copied.value = true;
    setTimeout(() => (copied.value = false), 2000);
  } catch {
    // Clipboard access is refused (an insecure page, or a denied permission):
    // the text stays in the modal to select by hand.
  }
}
</script>

<template>
  <section
    class="dy-license-card flex flex-col rounded-lg border border-default p-5"
  >
    <h3 class="text-lg font-semibold text-highlighted">{{ title }}</h3>
    <div v-if="content" class="mt-4 flex flex-col gap-2">
      <UModal :title="title" :description="file" :ui="{ content: 'max-w-4xl' }">
        <UButton
          block
          size="lg"
          variant="outline"
          icon="i-lucide-scroll-text"
          label="View the license"
        />
        <template #body>
          <pre
            class="dy-license-text font-mono text-sm whitespace-pre-wrap break-words text-default"
            >{{ content }}</pre
          >
        </template>
        <template #footer>
          <div class="flex w-full flex-wrap justify-end gap-2">
            <UButton
              variant="outline"
              :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
              :label="copied ? 'Copied' : 'Copy'"
              @click="copy"
            />
            <UButton
              :href="download"
              :download="file"
              icon="i-lucide-download"
              label="Download"
            />
          </div>
        </template>
      </UModal>
      <UButton
        block
        size="lg"
        :href="download"
        :download="file"
        icon="i-lucide-download"
        label="Download the license"
      />
    </div>
    <div v-else-if="safeLink" class="mt-4">
      <UButton
        block
        size="lg"
        :href="safeLink"
        target="_blank"
        rel="noopener"
        icon="i-lucide-external-link"
        label="Read the license"
      />
    </div>
    <p v-if="safeRepo" class="mt-3 text-sm text-muted">
      <a :href="safeRepo" target="_blank" rel="noopener" class="underline">
        View the license file in the repository
      </a>
    </p>
  </section>
</template>
