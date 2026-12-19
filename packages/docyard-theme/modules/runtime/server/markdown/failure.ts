import { setResponseHeader, setResponseStatus, type H3Event } from "h3";
import { markdownFailureText } from "../../../../nitro/markdown/failures";

// The prerenderer's answer for Markdown that cannot be written: the page and
// the cause in plain text, with which the build fails (modules/markdown.ts).
export function failure(event: H3Event, page: string, err: unknown): string {
  console.error(`[docyard] the Markdown of ${page} cannot be written:`, err);
  setResponseStatus(event, 500);
  setResponseHeader(event, "content-type", "text/plain; charset=utf-8");
  return markdownFailureText(page, err);
}
