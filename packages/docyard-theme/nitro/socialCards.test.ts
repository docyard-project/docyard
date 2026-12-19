import { createHooks } from "hookable";
import { describe, it, expect } from "vitest";
import {
  cardFile,
  createSlots,
  isCardRequest,
  missingCards,
  missingCardsMessage,
  PRERENDER_CARD_TIMEOUT,
  raiseCardTimeoutWhilePrerendering,
  socialImageUrls,
  throttleCards,
  withoutBase,
  type CardEvent,
} from "./socialCards";

const ROOT = { origin: "https://example.org", baseURL: "/" };
const BELOW = {
  origin: "https://example.org",
  baseURL: "/themes/pontoon/specimen/",
};

const CARD =
  "/_og/s/c_DocyardCard,title_CLI+Reference,description_Reference+for+the+docyard+command.,siteName_Docyard,section_Docs,p_Ii9kb2NzL2NsaSI.png";

// The route Nitro's prerenderer writes for a card a page names: nuxt-og-image
// names it in the `x-nitro-prerender` header with each comma escaped, Nitro
// decodes the header with decodeURIComponent, then the route with decodeURI,
// and writes the file at the route without the base path.
function writtenAs(url: string, base = "/"): string {
  const header = url.replace(/,/g, "%2C");
  const route = decodeURI(decodeURIComponent(header));
  return base === "/" ? route : route.slice(base.length - 1);
}

function page(...images: string[]): string {
  return [
    "<html><head>",
    '<meta property="og:title" content="CLI">',
    ...images.map((src) => `<meta property="og:image" content="${src}">`),
    ...images.map((src) => `<meta name="twitter:image" content="${src}">`),
    "</head><body></body></html>",
  ].join("\n");
}

describe("socialImageUrls", () => {
  it("reads og:image and twitter:image once each", () => {
    const url = `https://example.org${CARD}`;
    expect(socialImageUrls(page(url))).toEqual([url]);
  });

  it("reads the attributes in either order and unescapes them", () => {
    const html =
      '<meta content="https://example.org/_og/s/o_x.png?a=1&amp;b=2" property="og:image">';
    expect(socialImageUrls(html)).toEqual([
      "https://example.org/_og/s/o_x.png?a=1&b=2",
    ]);
  });

  it("finds none on a page without a social image", () => {
    expect(socialImageUrls(page())).toEqual([]);
  });
});

describe("cardFile", () => {
  it("is the file the prerenderer writes for the card", () => {
    expect(cardFile(`https://example.org${CARD}`, ROOT)).toBe(writtenAs(CARD));
  });

  it("drops the base path of a site below one", () => {
    const base = BELOW.baseURL;
    const url = `https://example.org/themes/pontoon/specimen${CARD}`;
    expect(cardFile(url, BELOW)).toBe(
      writtenAs(`/themes/pontoon/specimen${CARD}`, base),
    );
    expect(cardFile(url, BELOW)).toBe(CARD);
  });

  it("decodes escapes the way the prerenderer does", () => {
    const card = "/_og/s/c_DocyardCard,title_Fish+%26+Chips,p_x.png";
    expect(cardFile(`https://example.org${card}`, ROOT)).toBe(writtenAs(card));
    expect(cardFile(`https://example.org${card}`, ROOT)).toContain("Fish+&+");
  });

  it("is null for an image the prerenderer does not write", () => {
    // Rendered on request by a server, or not a card at all.
    expect(cardFile("https://example.org/_og/d/c_DocyardCard.png", ROOT)).toBe(
      null,
    );
    expect(cardFile("https://example.org/brand/card.png", ROOT)).toBe(null);
  });

  it("is null for an image on another host", () => {
    expect(cardFile(`https://other.example${CARD}`, ROOT)).toBe(null);
    expect(cardFile(`http://example.org${CARD}`, ROOT)).toBe(null);
    // A site without a URL names its cards without an origin.
    expect(cardFile(`https://example.org${CARD}`, { baseURL: "/" })).toBe(null);
  });

  it("takes an address without an origin for one on the site", () => {
    expect(cardFile(CARD, { baseURL: "/" })).toBe(CARD);
    expect(cardFile(CARD, ROOT)).toBe(CARD);
  });

  it("takes the site's URL with its path for the origin", () => {
    const site = { origin: "https://example.org/docs/", baseURL: "/docs/" };
    expect(cardFile(`https://example.org/docs${CARD}`, site)).toBe(CARD);
  });
});

describe("withoutBase", () => {
  // The prerenderer's route of a card, by which a failed card's cause is
  // kept, is the card's file once the base path is gone.
  it("gives the route of a card as cardFile gives its address", () => {
    const base = "/themes/pontoon/specimen/";
    const route = decodeURI(
      decodeURIComponent(
        `/themes/pontoon/specimen${CARD}`.replace(/,/g, "%2C"),
      ),
    );
    expect(withoutBase(route, base)).toBe(
      cardFile(`https://example.org/themes/pontoon/specimen${CARD}`, BELOW),
    );
    expect(withoutBase(CARD, "/")).toBe(CARD);
  });

  it("keeps a route outside the base path", () => {
    expect(withoutBase("/elsewhere/x.png", "/docs/")).toBe("/elsewhere/x.png");
    expect(withoutBase("/docsx/y.png", "/docs/")).toBe("/docsx/y.png");
  });
});

describe("missingCards", () => {
  const url = (card: string) => `https://example.org${card}`;

  it("passes when every card a page names was written", () => {
    const pages = new Map([["/docs/cli", [url(CARD)]]]);
    expect(missingCards(pages, ROOT, () => true, new Map())).toEqual([]);
  });

  it("names the page, the image and the prerenderer's error", () => {
    const pages = new Map([
      ["/docs/cli", [url(CARD)]],
      ["/", [url("/_og/s/o_abc.png")]],
    ]);
    const written = new Set(["/_og/s/o_abc.png"]);
    const causes = new Map([[writtenAs(CARD), "[408] Request Timeout"]]);
    expect(
      missingCards(pages, ROOT, (file) => written.has(file), causes),
    ).toEqual([
      {
        page: "/docs/cli",
        image: url(CARD),
        cause: "[408] Request Timeout",
      },
    ]);
  });

  it("says when the prerenderer wrote no file and reported no error", () => {
    const pages = new Map([["/", [url("/_og/s/o_abc.png")]]]);
    expect(missingCards(pages, ROOT, () => false, new Map())).toEqual([
      {
        page: "/",
        image: url("/_og/s/o_abc.png"),
        cause: "the build did not write it",
      },
    ]);
  });

  it("ignores a card on another host", () => {
    const pages = new Map([["/", [`https://other.example${CARD}`]]]);
    expect(missingCards(pages, ROOT, () => false, new Map())).toEqual([]);
  });

  it("ignores images the prerenderer does not write", () => {
    const pages = new Map([
      ["/", [url("/_og/d/c_DocyardCard.png"), url("/brand/card.png")]],
    ]);
    expect(missingCards(pages, ROOT, () => false, new Map())).toEqual([]);
  });
});

describe("missingCardsMessage", () => {
  it("lists each page with its image and cause", () => {
    const message = missingCardsMessage([
      {
        page: "/docs/cli",
        image: "https://example.org/_og/s/o_a.png",
        cause: "[408] Request Timeout",
      },
      {
        page: "/",
        image: "https://example.org/_og/s/o_b.png",
        cause: "the build did not write it",
      },
    ]);
    expect(message).toContain("2 pages name a social image");
    expect(message).toContain(
      "/docs/cli: https://example.org/_og/s/o_a.png ([408] Request Timeout)",
    );
    expect(message).toContain(
      "/: https://example.org/_og/s/o_b.png (the build did not write it)",
    );
  });

  it("speaks of one page in the singular", () => {
    const message = missingCardsMessage([
      { page: "/", image: "https://example.org/_og/s/o_b.png", cause: "x" },
    ]);
    expect(message).toContain("1 page names a social image");
  });
});

describe("isCardRequest", () => {
  it("is a request for a card the prerenderer writes", () => {
    expect(isCardRequest(CARD)).toBe(true);
    expect(isCardRequest(`/themes/pontoon/specimen${CARD}`)).toBe(true);
    expect(isCardRequest("/_og/d/c_DocyardCard.png")).toBe(false);
    expect(isCardRequest("/docs/cli")).toBe(false);
  });
});

describe("createSlots", () => {
  const tick = () => new Promise((r) => setTimeout(r, 0));

  it("lets one task run at a time, in the order they asked", async () => {
    const slots = createSlots(1);
    const order: string[] = [];
    const first = await slots.acquire();
    const second = slots.acquire().then((release) => {
      order.push("second");
      return release;
    });
    const third = slots.acquire().then((release) => {
      order.push("third");
      return release;
    });
    await tick();
    expect(order).toEqual([]);
    first();
    (await second)();
    (await third)();
    expect(order).toEqual(["second", "third"]);
  });

  it("frees a slot once, however often it is released", async () => {
    const slots = createSlots(1);
    const first = await slots.acquire();
    let ran = 0;
    const waiting = [slots.acquire(), slots.acquire()].map((p) =>
      p.then((release) => {
        ran++;
        return release;
      }),
    );
    first();
    first();
    await tick();
    expect(ran).toBe(1);
    (await waiting[0])();
    await tick();
    expect(ran).toBe(2);
  });

  it("runs as many tasks at once as it has slots", async () => {
    const slots = createSlots(2);
    const a = await slots.acquire();
    const b = await slots.acquire();
    let ran = false;
    const c = slots.acquire().then((release) => {
      ran = true;
      return release;
    });
    await tick();
    expect(ran).toBe(false);
    b();
    (await c)();
    a();
    expect(ran).toBe(true);
  });
});

describe("throttleCards", () => {
  const tick = () => new Promise((r) => setTimeout(r, 0));
  const request = (path: string): CardEvent => ({ path, context: {} });

  // Calls the `request` hook of `event` and tells whether it has returned.
  function arrive(hooks: ReturnType<typeof createHooks>, event: CardEvent) {
    const state = { passed: false };
    const done = hooks.callHook("request", event).then(() => {
      state.passed = true;
    });
    return { state, done };
  }

  async function twoCards() {
    const hooks = createHooks();
    throttleCards(hooks);
    const first = request(CARD);
    const second = request("/_og/s/o_second.png");
    const a = arrive(hooks, first);
    await a.done;
    const b = arrive(hooks, second);
    await tick();
    return { hooks, first, second, b };
  }

  it("holds a second card until the first is sent", async () => {
    const { hooks, first, b } = await twoCards();
    expect(b.state.passed).toBe(false);
    await hooks.callHook("beforeResponse", first, { body: "" });
    await b.done;
    expect(b.state.passed).toBe(true);
  });

  it("frees the slot when the response is done", async () => {
    const { hooks, first, b } = await twoCards();
    await hooks.callHook("afterResponse", first, { body: "" });
    await b.done;
    expect(b.state.passed).toBe(true);
  });

  it("frees the slot when the request ends in an error", async () => {
    const { hooks, first, b } = await twoCards();
    await hooks.callHook("error", new Error("render failed"), {
      event: first,
      tags: ["request"],
    });
    await b.done;
    expect(b.state.passed).toBe(true);
  });

  it("keeps the slot for an error captured during the request", async () => {
    const { hooks, first, b } = await twoCards();
    // event.captureError(error) reports the error with the event alone.
    await hooks.callHook("error", new Error("captured"), { event: first });
    await tick();
    expect(b.state.passed).toBe(false);
    await hooks.callHook("beforeResponse", first, { body: "" });
    await b.done;
    expect(b.state.passed).toBe(true);
  });

  it("frees the slot once for both response hooks", async () => {
    const { hooks, first, second, b } = await twoCards();
    const third = arrive(hooks, request("/_og/s/o_third.png"));
    await hooks.callHook("beforeResponse", first, { body: "" });
    await hooks.callHook("afterResponse", first, { body: "" });
    await b.done;
    await tick();
    // The second card holds the slot; the first card's two hooks freed it
    // once, so the third still waits.
    expect(third.state.passed).toBe(false);
    await hooks.callHook("beforeResponse", second, { body: "" });
    await third.done;
    expect(third.state.passed).toBe(true);
  });

  it("never holds up a page", async () => {
    const { hooks } = await twoCards();
    const page = arrive(hooks, request("/docs/cli"));
    await tick();
    expect(page.state.passed).toBe(true);
  });
});

describe("raiseCardTimeoutWhilePrerendering", () => {
  // Nitro's runtime config as Nuxt gives it, with nuxt-og-image's part.
  const runtimeConfig = () => ({
    app: { baseURL: "/" },
    "nuxt-og-image": {
      version: "6.8.0",
      security: { renderTimeout: 15_000, imageFetchTimeout: 3_000 },
    },
  });

  async function prerenderConfig(config: Record<string, unknown>) {
    const hooks = createHooks();
    raiseCardTimeoutWhilePrerendering(hooks);
    await hooks.callHook("prerender:config", config);
    return config;
  }

  // A card's render is not cut off after nuxt-og-image's 15 seconds while
  // prerendering, however long the machine takes.
  it("gives the prerenderer the long render timeout", async () => {
    const config = await prerenderConfig({ runtimeConfig: runtimeConfig() });
    expect(config.runtimeConfig).toEqual({
      app: { baseURL: "/" },
      "nuxt-og-image": {
        version: "6.8.0",
        security: {
          renderTimeout: PRERENDER_CARD_TIMEOUT,
          imageFetchTimeout: 3_000,
        },
      },
    });
  });

  // The config the prerenderer gets is a shallow copy of the one the built
  // server is made with, which keeps the 15 seconds for a card it renders on
  // request.
  it("leaves the built server's runtime config as it is", async () => {
    const shared = runtimeConfig();
    await prerenderConfig({ runtimeConfig: shared });
    expect(shared).toEqual(runtimeConfig());
  });

  it("leaves a site without social cards as it is", async () => {
    const config = await prerenderConfig({
      runtimeConfig: { app: { baseURL: "/" } },
    });
    expect(config.runtimeConfig).toEqual({ app: { baseURL: "/" } });
  });

  // setTimeout and AbortSignal.timeout fire at once for a delay of 0 and
  // after 1 ms for one past 2^31 - 1 ms.
  it("is a timeout every timer keeps", () => {
    expect(PRERENDER_CARD_TIMEOUT).toBeGreaterThan(15_000);
    expect(PRERENDER_CARD_TIMEOUT).toBeLessThanOrEqual(2 ** 31 - 1);
  });

  // A card that hangs holds the one slot, so every card after it waits; the
  // build fails on it well before the 15 minutes the render-modes e2e gives
  // a build, so the error names the card.
  it("stops a hung card within minutes", () => {
    expect(PRERENDER_CARD_TIMEOUT).toBeGreaterThanOrEqual(60_000);
    expect(PRERENDER_CARD_TIMEOUT).toBeLessThanOrEqual(5 * 60_000);
  });
});
