import type { H3Event } from "h3";
import { defineNitroPlugin } from "nitropack/runtime";
import { createSlots, isCardRequest } from "../../../nitro/socialCards";

// Lets the prerenderer render one social card at a time.
//
// Nuxt prerenders four routes per CPU at once, and once the pages are done
// most of them are cards. Satori and resvg render a card synchronously on the
// prerenderer's one thread, so the cards finish one after another however
// many are requested together, while nuxt-og-image gives each request
// 15 seconds from the moment it arrives. On a machine with many CPUs the
// cards at the back of the line ran out of time and were never written.
// A card request now waits here, before nuxt-og-image starts its clock, until
// the card before it is done. A server rendering cards on request is left as
// it is.
const RELEASE = "docyardSocialCardSlot";

export default defineNitroPlugin((nitroApp) => {
  if (!import.meta.prerender) return;
  const slots = createSlots(1);
  const release = (event: H3Event | undefined) => {
    const free = event?.context[RELEASE] as (() => void) | undefined;
    free?.();
  };
  nitroApp.hooks.hook("request", async (event) => {
    if (!isCardRequest(event.path)) return;
    event.context[RELEASE] = await slots.acquire();
  });
  // Every response passes one of these; the slot is freed once.
  nitroApp.hooks.hook("beforeResponse", (event) => release(event));
  nitroApp.hooks.hook("afterResponse", (event) => release(event));
  nitroApp.hooks.hook("error", (_error, { event }) => release(event));
});
