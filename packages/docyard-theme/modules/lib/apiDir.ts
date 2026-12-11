import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import {
  parseApiFile,
  parseApiVersions,
  type ExtractedApi,
} from "../../app/utils/apiFile";
import type { ApiVersions } from "../../app/utils/apiRoute";

/** What the command wrote to public/docyard/. */
export interface ApiDir {
  files: ExtractedApi[];
  versionLists: { name: string; versions: ApiVersions }[];
  /** Files that could not be read; the theme leaves them out. */
  warnings: string[];
}

const DOCS = /\.docs\.json$/;
const VERSIONS = /\.versions\.json$/;

function sortedEntries(dir: string) {
  return readdirSync(dir, { withFileTypes: true }).sort((a, b) =>
    a.name.localeCompare(b.name),
  );
}

/**
 * Read the extracted APIs from `dir`, in its four layouts:
 * `<name>.docs.json` (an unversioned API), `<name>.versions.json` with
 * `<name>/<slug>/<name>.docs.json` (a versioned API, one directory per
 * version), and `@<site>/<name>.docs.json` (an API of a past site version).
 * A file of another schema version or a damaged one is left out with a
 * warning that tells the author to extract again. A listed version without a
 * file is left to `planApis`, which drops it.
 */
export function readApiDir(dir: string): ApiDir {
  const out: ApiDir = { files: [], versionLists: [], warnings: [] };
  if (!existsSync(dir)) return out;

  const read = (path: string, push: (text: string) => void) => {
    try {
      push(readFileSync(path, "utf8"));
    } catch (err) {
      out.warnings.push((err as Error).message);
    }
  };
  const entries = sortedEntries(dir);

  for (const entry of entries) {
    if (!entry.isFile() || !DOCS.test(entry.name)) continue;
    const name = entry.name.replace(DOCS, "");
    const path = join(dir, entry.name);
    read(path, (text) =>
      out.files.push({
        mount: { name, version: null, site: null },
        file: parseApiFile(text, path),
      }),
    );
  }

  for (const entry of entries) {
    if (!entry.isFile() || !VERSIONS.test(entry.name)) continue;
    const path = join(dir, entry.name);
    read(path, (text) => {
      const list = parseApiVersions(text, path);
      out.versionLists.push(list);
      for (const { slug } of list.versions.versions) {
        const file = join(dir, list.name, slug, `${list.name}.docs.json`);
        if (!existsSync(file)) continue;
        read(file, (docs) =>
          out.files.push({
            mount: { name: list.name, version: slug, site: null },
            file: parseApiFile(docs, file),
          }),
        );
      }
    });
  }

  for (const entry of entries) {
    if (!entry.isDirectory() || !entry.name.startsWith("@")) continue;
    const site = entry.name.slice(1);
    const siteDir = join(dir, entry.name);
    for (const file of sortedEntries(siteDir)) {
      if (!file.isFile() || !DOCS.test(file.name)) continue;
      const path = join(siteDir, file.name);
      read(path, (text) =>
        out.files.push({
          mount: { name: file.name.replace(DOCS, ""), version: null, site },
          file: parseApiFile(text, path),
        }),
      );
    }
  }
  return out;
}
