import { parseBibTeX } from "../utils/bibtex";
import { DEFAULT_BIBLIOGRAPHY_PATH } from "../utils/csl";

export function useBibliography(path = DEFAULT_BIBLIOGRAPHY_PATH) {
  const read = usePublicFile();
  return useAsyncData(`docyard:bib:${path}`, async () => {
    try {
      return parseBibTeX(await read(path));
    } catch (err) {
      console.error(`Failed to fetch or parse bibliography at ${path}:`, err);
      throw err;
    }
  });
}
