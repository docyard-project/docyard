import { addVitePlugin, defineNuxtModule } from "@nuxt/kit";
import { basePathOnTargetLinks, isLinkComponent } from "./lib/linkComponent";

// Every link of the site, Markdown links and buttons included, is rendered by
// Nuxt UI's Link.vue. It puts the base path before a plain internal link, but
// writes the address of a link with a `target` as it is, so on a site below a
// path `/guide` opened in a new tab left the site. The component is changed
// while Vite compiles it, since the other components of Nuxt UI import it
// directly and no override of ours would reach them.
export default defineNuxtModule({
  meta: { name: "docyard-links" },
  setup() {
    addVitePlugin({
      name: "docyard:links",
      enforce: "pre",
      transform(code, id) {
        return isLinkComponent(id)
          ? { code: basePathOnTargetLinks(code), map: null }
          : undefined;
      },
    });
  },
});
