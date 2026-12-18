export function useDocyardOgImage(
  title: string | undefined,
  description: string | undefined,
  section?: string,
) {
  // nuxt-og-image's dev preview island causes a hydration node mismatch
  // in the managed application (which lacks a full Nuxt scaffold and
  // node_modules structure). A built site renders the images (while
  // prerendering, or on request on a Node server), so the dev preview is
  // skipped.
  if (import.meta.dev) {
    return;
  }

  const { ogImage, name: docyardName, repoUrl } = useAppConfig().docyard ?? {};
  if (ogImage?.enabled !== false) {
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    defineOgImage((ogImage?.template || "DocyardCard") as any, {
      title: title || "",
      description,
      siteName: docyardName || "Docs",
      repoUrl: repoUrl || "",
      section,
    });
  }
}
