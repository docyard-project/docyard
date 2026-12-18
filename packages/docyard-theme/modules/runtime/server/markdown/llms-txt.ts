import { defineEventHandler, setResponseHeader, setResponseStatus } from "h3";
import { useAppConfig } from "#imports";
import { siteAddress } from "../../../../nitro/markdown/address";
import { llmsPageEntry, llmsTxt } from "../../../../nitro/markdown/llms";
import { loadLlmsListing } from "./data";

// The site's llms.txt: its title and description, the content pages and API
// indexes in the LLM files at their Markdown addresses (their own addresses
// when they have no Markdown), and the link to llms-full.txt. 404 when it
// would list nothing.
export default defineEventHandler(async (event) => {
  const { site, pages, apis } = await loadLlmsListing(event);
  setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
  if (pages.length === 0 && apis.length === 0) {
    setResponseStatus(event, 404);
    return `Not found: ${siteAddress("/llms.txt", site.base, "")}\n`;
  }
  const docyard = useAppConfig().docyard ?? {};
  return llmsTxt({
    title: docyard.name ?? "",
    description: docyard.description ?? "",
    pages: pages.map((page) => llmsPageEntry(page, site.link)),
    apis: apis.map((api) => ({ title: api.title, href: site.link(api.path) })),
    fullHref: siteAddress("/llms-full.txt", site.base, site.settings.origin),
  });
});
