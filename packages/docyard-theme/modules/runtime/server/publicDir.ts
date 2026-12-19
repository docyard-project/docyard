import { readFile } from "node:fs/promises";
import { join } from "node:path";

// A file of the public directory in the working directory, the site root in
// development and while prerendering, where the server's own fetch does not
// reach the public files (see app/utils/publicFile.ts). Server code only: it
// reads the disk.
export function readPublicDir(path: string): Promise<string> {
  return readFile(join(process.cwd(), "public", path), "utf8");
}
