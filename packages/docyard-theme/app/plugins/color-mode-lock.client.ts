// Applies docyard.colorMode. "light" or "dark" forces that color mode (the
// header and footer hide their toggles in that case); "auto" leaves the choice
// to the reader. The reader's own preference is kept under a separate storage
// key while a mode is forced, and restored once the option returns to "auto",
// so forcing never permanently overwrites it. The option is watched, so a
// runtime updateAppConfig switch takes effect immediately.

const READER_PREFERENCE_KEY = "docyard-reader-color-mode";

function readSaved(): string | null {
  try {
    return localStorage.getItem(READER_PREFERENCE_KEY);
  } catch {
    return null;
  }
}

function writeSaved(value: string | null) {
  try {
    if (value === null) localStorage.removeItem(READER_PREFERENCE_KEY);
    else localStorage.setItem(READER_PREFERENCE_KEY, value);
  } catch {
    // Storage unavailable (private mode, blocked site data): the forced
    // mode still applies, only the restore after "auto" is lost.
  }
}

export default defineNuxtPlugin((nuxtApp) => {
  const appConfig = useAppConfig();
  const colorMode = useColorMode();

  const forced = computed(() => {
    const mode = appConfig.docyard?.colorMode;
    return mode === "light" || mode === "dark" ? mode : null;
  });

  const apply = (mode: "light" | "dark" | null) => {
    if (mode) {
      if (readSaved() === null) writeSaved(colorMode.preference);
      colorMode.preference = mode;
    } else {
      const saved = readSaved();
      if (saved !== null) {
        colorMode.preference = saved;
        writeSaved(null);
      }
    }
  };

  // Starts once the app has mounted, after the color mode module has read
  // the stored preference. Restoring earlier would be overwritten by that
  // read, and on a reload while a mode is forced, the forced mode would then
  // be saved as the reader's own choice.
  nuxtApp.hook("app:mounted", () => {
    watch(forced, apply, { immediate: true });
  });
});
