/**
 * The name of the site's logo for assistive technology: the configured logo
 * text, else the header title, else the site name. A logo is always the link
 * to the home page, so this is also the link's accessible name.
 */
export function useLogoName() {
  const appConfig = useAppConfig();
  return computed(
    () =>
      appConfig.header?.logo?.alt ||
      appConfig.header?.title ||
      appConfig.docyard?.name ||
      "Docs",
  );
}
