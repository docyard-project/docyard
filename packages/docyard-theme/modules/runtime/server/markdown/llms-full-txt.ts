import { defineEventHandler, setResponseHeader, setResponseStatus } from "h3";
import { siteAddress } from "../../../../nitro/markdown/address";
import { llmsFullTxt } from "../../../../nitro/markdown/llms";
import { pageToMarkdown } from "../../../../nitro/markdown/page";
import { buildPageContext, loadLlmsListing } from "./data";

// The site's llms-full.txt: the Markdown of every content page llms.txt
// lists, in its order, whether or not the page has a Markdown address. It
// answers whenever llms.txt does, so llms.txt's link to it holds; 404 when
// llms.txt would list nothing.
export default defineEventHandler(async (event) => {
  const { site, pages, apis } = await loadLlmsListing(event);
  setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
  if (pages.length === 0 && apis.length === 0) {
    setResponseStatus(event, 404);
    return `Not found: ${siteAddress("/llms-full.txt", site.base, "")}\n`;
  }
  const documents: string[] = [];
  for (const page of pages) {
    const ctx = await buildPageContext(event, site, page);
    documents.push(pageToMarkdown(page, ctx));
  }
  return llmsFullTxt(documents);
});
