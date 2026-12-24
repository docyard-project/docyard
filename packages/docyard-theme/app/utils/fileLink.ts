/**
 * Whether a path ends like a file name (`/references.bib`, `/paper.pdf`).
 * A version such as `/v1.0` does not: an extension starts with a letter.
 */
export function isFilePath(path: string): boolean {
  return /[^/]\.[a-z][a-z0-9]*$/i.test(path);
}
