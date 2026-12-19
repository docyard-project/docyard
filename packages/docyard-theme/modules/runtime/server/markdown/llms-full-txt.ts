import { defineEventHandler, setResponseHeader, setResponseStatus } from "h3";
import { siteAddress } from "../../../../nitro/markdown/address";
import { llmsFiles, llmsFullTxt } from "../../../../nitro/markdown/llms";
import { pageToMarkdown } from "../../../../nitro/markdown/page";
import { buildPageContext, loadListedPages, loadLlmsListing } from "./data";
import { failure } from "./failure";
import { prerendering } from "./prerendering";

// The site's llms-full.txt: the Markdown of every content page llms.txt
// lists, in its order, whether or not the page has a Markdown address. 404
// when no page is listed (llmsFiles); llms.txt then does not link it.
export default defineEventHandler(async (event) => {
  // Only while prerendering does reading the content throw.
  let listing: Awaited<ReturnType<typeof loadLlmsListing>>;
  try {
    listing = await loadLlmsListing(event);
  } catch (err) {
    return failure(event, "/llms-full.txt", err);
  }
  const { site, apis } = listing;
  const written = llmsFiles(listing.pages.length > 0, apis.length > 0);
  setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
  if (!written.includes("llms-full.txt")) {
    setResponseStatus(event, 404);
    return `Not found: ${siteAddress("/llms-full.txt", site.base, "")}\n`;
  }
  // The bodies are read only for a file that is written.
  let pages: Awaited<ReturnType<typeof loadListedPages>>;
  try {
    pages = await loadListedPages(event, listing);
  } catch (err) {
    return failure(event, "/llms-full.txt", err);
  }
  const documents: string[] = [];
  for (const page of pages) {
    const ctx = await buildPageContext(event, site, page);
    try {
      documents.push(pageToMarkdown(page, ctx));
    } catch (err) {
      // As the Markdown of a page (see middleware.ts).
      if (!prerendering()) throw err;
      return failure(event, page.path, err);
    }
  }
  return llmsFullTxt(documents);
});
