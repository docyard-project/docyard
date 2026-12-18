import { parseBibTeX } from "../utils/bibtex";

export function useBibliography(path = "/references.bib") {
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
