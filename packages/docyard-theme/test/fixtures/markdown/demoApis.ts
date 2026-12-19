// The demo's four API files, as the extractors write them,
// for tests of the API Markdown writer.
// The specimen site ships the same files under templates/specimen/api/,
// tracked and kept current by the Go package's specimen tests,
// so the tests read them there:
// demo/public/docyard/ is ignored and exists only after a build.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { parseApiFile } from "../../../app/utils/apiFile";
import type { DocyardFile } from "../../../app/types/docyard-api";

const SPECIMEN_APIS = resolve(
  import.meta.dirname,
  "../../../../../templates/specimen/api",
);

export const DEMO_APIS = [
  "docyard_demo_py",
  "docyard_demo_rs",
  "docyard-demo-ts",
  "widgets",
] as const;

export type DemoApi = (typeof DEMO_APIS)[number];

export function demoApi(name: DemoApi): DocyardFile {
  const file = `${name}.docs.json`;
  return parseApiFile(readFileSync(resolve(SPECIMEN_APIS, file), "utf8"), file);
}
