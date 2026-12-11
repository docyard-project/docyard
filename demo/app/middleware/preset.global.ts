/**
 * Keeps the `?preset=` and `?navigation=` queries on internal navigation.
 * Links in the content carry no query, so without this a click would fall
 * back to the default preset and navigation mode. A page opened in a new tab
 * from a link still loses them.
 */
const KEPT = ["preset", "navigation"] as const;

export default defineNuxtRouteMiddleware((to, from) => {
  const missing = KEPT.filter((key) => !to.query[key] && from.query[key]);
  if (!missing.length) return;
  const query = { ...to.query };
  for (const key of missing) query[key] = from.query[key];
  return navigateTo({ path: to.path, hash: to.hash, query }, { replace: true });
});
