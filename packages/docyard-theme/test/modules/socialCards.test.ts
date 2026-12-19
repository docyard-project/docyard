import { createHooks } from "hookable";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { PRERENDER_CARD_TIMEOUT } from "../../nitro/socialCards";

// The module's calls into Nuxt, recorded.
const kit = vi.hoisted(() => ({ serverPlugins: [] as string[] }));

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
  createResolver: () => ({ resolve: (path: string) => path }),
  addServerPlugin: (plugin: string) => kit.serverPlugins.push(plugin),
}));

const { default: socialCardsModule } =
  await import("../../modules/social-cards");

type Hook = (...args: unknown[]) => unknown;

let hooks: [string, Hook][];

beforeEach(() => {
  hooks = [];
  kit.serverPlugins.length = 0;
});

function setup(dev = false) {
  const module = socialCardsModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup(
    {},
    {
      options: { dev },
      hook: (name: string, fn: Hook) => hooks.push([name, fn]),
    },
  );
}

// Nitro as the module sees it in `nitro:init`, with real hooks.
async function initNitro() {
  const nitro = {
    hooks: createHooks(),
    options: { baseURL: "/", output: { publicDir: "/nowhere" } },
  };
  for (const [name, fn] of hooks) {
    if (name === "nitro:init") await fn(nitro);
  }
  return nitro;
}

describe("the social cards module", () => {
  // The prerenderer Nitro builds gets the long card timeout through the
  // module's hook on the main Nitro instance.
  it("gives the prerenderer the long card timeout", async () => {
    setup();
    const nitro = await initNitro();
    const config = {
      runtimeConfig: {
        "nuxt-og-image": { security: { renderTimeout: 15_000 } },
      },
    };
    await nitro.hooks.callHook("prerender:config", config);
    expect(config.runtimeConfig["nuxt-og-image"].security.renderTimeout).toBe(
      PRERENDER_CARD_TIMEOUT,
    );
  });

  it("adds the card throttle", () => {
    setup();
    expect(kit.serverPlugins).toEqual(["./runtime/server/social-cards"]);
  });

  // The development server prerenders nothing.
  it("does nothing for the development server", () => {
    setup(true);
    expect(hooks).toEqual([]);
    expect(kit.serverPlugins).toEqual([]);
  });
});
