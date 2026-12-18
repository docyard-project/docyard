// The demo's four API files, as the extractors write them,
// for tests of the API Markdown writer.
// The demo's own copies sit in demo/public/docyard/,
// which is ignored and exists only after a build,
// so the tests read these committed copies.
//
// To regenerate them after an extractor changes, inside `nix develop`
// from the repository root:
//
//   go build -C packages/docyard -o /tmp/docyard ./cmd/docyard
//   (cd demo && /tmp/docyard extract all --no-cache --out /tmp/demo-apis)
//
// then copy each /tmp/demo-apis/<name>.docs.json
// to api/<name>.json beside this file
// (the repository ignores *.docs.json outside the extractors' testdata)
// and run treefmt, as the commit hook does, which formats them with Prettier.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { parseApiFile } from "../../../app/utils/apiFile";
import type { DocyardFile } from "../../../app/types/docyard-api";

export const DEMO_APIS = [
  "docyard_demo_py",
  "docyard_demo_rs",
  "docyard-demo-ts",
  "widgets",
] as const;

export type DemoApi = (typeof DEMO_APIS)[number];

export function demoApi(name: DemoApi): DocyardFile {
  const path = resolve(import.meta.dirname, "api", `${name}.json`);
  return parseApiFile(readFileSync(path, "utf8"), `${name}.json`);
}
