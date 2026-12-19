// Whether this server is Nitro's prerenderer (a module of its own, so tests
// can answer it).
export function prerendering(): boolean {
  return import.meta.prerender === true;
}
