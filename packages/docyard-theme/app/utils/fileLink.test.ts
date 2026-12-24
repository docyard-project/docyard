import { describe, expect, it } from "vitest";
import { isFilePath } from "./fileLink";

describe("isFilePath", () => {
  it.each(["/references.bib", "/files/paper.PDF", "/data.tar.gz", "/a.mp4"])(
    "takes %s for a file",
    (path) => expect(isFilePath(path)).toBe(true),
  );
  it.each(["/", "/guide", "/v1.0", "/v1.0/guide", "/docs.d/guide", "/.well"])(
    "takes %s for a page",
    (path) => expect(isFilePath(path)).toBe(false),
  );
});
