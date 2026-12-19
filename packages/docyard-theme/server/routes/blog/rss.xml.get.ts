import { createError, defineEventHandler, getRequestURL, setHeader } from "h3";
import { queryCollection } from "@nuxt/content/nitro";
import { useAppConfig } from "#imports";
import { useRuntimeConfig } from "nitropack/runtime";
import { getSiteConfig } from "#site-config/server/composables/getSiteConfig";
import { newestFirst } from "../../../app/utils/newestFirst";
import { buildRssFeed, feedSiteUrl } from "../../../nitro/rssFeed";

export default defineEventHandler(async (event) => {
  let docs;
  try {
    docs = await queryCollection(event, "content")
      .where("path", "LIKE", "/blog/%")
      .all();
  } catch (err) {
    throw createError({
      statusCode: 500,
      statusMessage: "Failed to build blog RSS feed",
      cause: err,
    });
  }

  const posts = newestFirst(
    docs.map((d) => {
      const meta = (d as { meta?: Record<string, unknown> }).meta ?? {};
      return {
        title: d.title ?? "",
        path: d.path,
        description: d.description,
        date: meta.date as string | undefined,
      };
    }),
    (post) => post.date,
  );

  const appConfig = useAppConfig();
  const siteUrl = feedSiteUrl(
    getSiteConfig(event).url,
    useRuntimeConfig(event).app.baseURL,
    getRequestURL(event).origin,
  );

  const xml = buildRssFeed({
    title:
      appConfig.docyard?.blog?.feed?.title || appConfig.docyard?.name || "Blog",
    description: appConfig.docyard?.blog?.feed?.description || "",
    siteUrl,
    items: posts,
  });

  setHeader(event, "content-type", "application/xml; charset=utf-8");
  return xml;
});
