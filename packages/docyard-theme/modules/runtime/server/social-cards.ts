import { defineNitroPlugin } from "nitropack/runtime";
import { throttleCards, type CardHooks } from "../../../nitro/socialCards";

// Lets the prerenderer render one social card at a time (see throttleCards).
//
// Nuxt prerenders four routes per CPU at once, and once the pages are done
// most of them are cards. Satori and resvg render a card synchronously on the
// prerenderer's one thread, so the cards finish one after another however
// many are requested together, while nuxt-og-image gives each render
// 15 seconds, counted from when its handler starts the render, which every
// card in flight does at about the same time. On a machine with many CPUs the
// cards at the back of the line ran out of time and were never written.
// A card request now waits in Nitro's `request` hook, before its handler
// runs, until the card before it is done, so the time nuxt-og-image counts
// is the card's own. (The prerenderer also gives a card far longer than
// 15 seconds; see PRERENDER_CARD_TIMEOUT.) A server rendering cards on
// request is left as it is.
export default defineNitroPlugin((nitroApp) => {
  if (import.meta.prerender) throttleCards(nitroApp.hooks as CardHooks);
});
