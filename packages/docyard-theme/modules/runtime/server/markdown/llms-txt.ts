import { defineEventHandler, setResponseHeader, setResponseStatus } from "h3";
import { useAppConfig } from "#imports";
import { siteAddress } from "../../../../nitro/markdown/address";
import {
  llmsFiles,
  llmsPageEntry,
  llmsTxt,
} from "../../../../nitro/markdown/llms";
import { loadLlmsListing } from "./data";
import { failure } from "./failure";

// The site's llms.txt: its title and description, the content pages and API
// indexes in the LLM files at their Markdown addresses (their own addresses
// when they have no Markdown), the link to llms-full.txt when a page is
// listed, and on a family root the members' llms.txt. 404 when it would list
// nothing.
export default defineEventHandler(async (event) => {
  // Only while prerendering does reading the content throw.
  let listing: Awaited<ReturnType<typeof loadLlmsListing>>;
  try {
    listing = await loadLlmsListing(event);
  } catch (err) {
    return failure(event, "/llms.txt", err);
  }
  const { site, pages, apis } = listing;
  // A family root's links to its members are a section of this file, not a
  // reason for one: a root that lists no page and no API writes no llms.txt.
  // A root has a home page in practice, so this does not occur.
  const written = llmsFiles(pages.length > 0, apis.length > 0);
  setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
  if (!written.includes("llms.txt")) {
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
    family: site.settings.familyLlms.map(({ label, url }) => ({
      title: label,
      href: url,
    })),
  });
});
