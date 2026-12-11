export interface BibEntry {
  key: string;
  type: string;
  author?: string;
  title?: string;
  journal?: string;
  booktitle?: string;
  publisher?: string;
  year?: string;
  volume?: string;
  number?: string;
  pages?: string;
  doi?: string;
  url?: string;
  institution?: string;
  edition?: string;
  note?: string;
}

const ACUTE: Record<string, string> = {
  a: "á",
  e: "é",
  i: "í",
  o: "ó",
  u: "ú",
  y: "ý",
  A: "Á",
  E: "É",
  I: "Í",
  O: "Ó",
  U: "Ú",
  Y: "Ý",
};
const GRAVE: Record<string, string> = {
  a: "à",
  e: "è",
  i: "ì",
  o: "ò",
  u: "ù",
  A: "À",
  E: "È",
  I: "Ì",
  O: "Ò",
  U: "Ù",
};
const UMLAUT: Record<string, string> = {
  a: "ä",
  e: "ë",
  i: "ï",
  o: "ö",
  u: "ü",
  A: "Ä",
  E: "Ë",
  I: "Ï",
  O: "Ö",
  U: "Ü",
};
const DOUBLE_ACUTE: Record<string, string> = { o: "ő", u: "ű", O: "Ő", U: "Ű" };
const CIRCUMFLEX: Record<string, string> = {
  a: "â",
  e: "ê",
  i: "î",
  o: "ô",
  u: "û",
};
const TILDE: Record<string, string> = { a: "ã", n: "ñ", o: "õ" };
const CEDILLA: Record<string, string> = { c: "ç", C: "Ç" };

function latexToText(s: string): string {
  return s
    .replace(/\{\\H\s+([ouOU])\}/g, (_, c) => DOUBLE_ACUTE[c] ?? c)
    .replace(/\\H\{([ouOU])\}/g, (_, c) => DOUBLE_ACUTE[c] ?? c)
    .replace(/\{\\'\s*([a-zA-Z])\}/g, (_, c) => ACUTE[c] ?? c)
    .replace(/\\'\{([a-zA-Z])\}/g, (_, c) => ACUTE[c] ?? c)
    .replace(/\{\\`\s*([a-zA-Z])\}/g, (_, c) => GRAVE[c] ?? c)
    .replace(/\{\\"\s*([a-zA-Z])\}/g, (_, c) => UMLAUT[c] ?? c)
    .replace(/\{\\\^\s*([a-zA-Z])\}/g, (_, c) => CIRCUMFLEX[c] ?? c)
    .replace(/\{\\~\s*([a-zA-Z])\}/g, (_, c) => TILDE[c] ?? c)
    .replace(/\\c\{([a-zA-Z])\}/g, (_, c) => CEDILLA[c] ?? c)
    .replace(/\\ss\b/g, "ß")
    .replace(/\\ae\b/g, "æ")
    .replace(/\\oe\b/g, "œ")
    .replace(/\\o\b/g, "ø")
    .replace(/\\aa\b/g, "å")
    .replace(/\$([^$]*)\$/g, "$1")
    .replace(/\\varepsilon\b/g, "ε")
    .replace(/\\epsilon\b/g, "ε")
    .replace(/\\texttt\{([^{}]*)\}/g, "$1")
    .replace(/\\text\{([^{}]*)\}/g, "$1")
    .replace(/\\emph\{([^{}]*)\}/g, "$1")
    .replace(/\\&/g, "&")
    .replace(/``/g, "“")
    .replace(/''/g, "”")
    .replace(/\{([^{}]*)\}/g, "$1")
    .replace(/--/g, "–")
    .replace(/\\[a-zA-Z]+\s*/g, "")
    .replace(/\s+/g, " ")
    .trim();
}

function isEscaped(text: string, pos: number): boolean {
  let count = 0;
  let i = pos - 1;
  while (i >= 0 && text[i] === "\\") {
    count++;
    i--;
  }
  return count % 2 === 1;
}

function skipBraceValue(
  text: string,
  start: number,
): { value: string; end: number } {
  let depth = 1;
  let i = start + 1;
  while (i < text.length && depth > 0) {
    if (text[i] === "{" && !isEscaped(text, i)) depth++;
    else if (text[i] === "}" && !isEscaped(text, i)) depth--;
    i++;
  }
  return {
    value: text
      .slice(start + 1, i - 1)
      .replace(/\s+/g, " ")
      .trim(),
    end: i,
  };
}

/**
 * Parse a BibTeX file (or a single pasted entry) into structured entries.
 * Exported so other consumers of raw BibTeX text (e.g. DocyardCiteUs.vue's
 * pasted-citation path) reuse this brace-aware, LaTeX-accent-aware parser
 * instead of a partial reimplementation.
 */
export function parseBibTeX(text: string): BibEntry[] {
  const entries: BibEntry[] = [];
  const stripped = text.replace(/^%.*$/gm, "");

  let pos = 0;
  while (pos < stripped.length) {
    const atPos = stripped.indexOf("@", pos);
    if (atPos === -1) break;
    pos = atPos;

    const typeRegex = /@(\w+)\s*\{/iy;
    typeRegex.lastIndex = pos;
    const typeMatch = typeRegex.exec(stripped);
    if (!typeMatch) {
      pos++;
      continue;
    }

    const entryType = typeMatch[1]!.toLowerCase();
    pos += typeMatch[0].length;

    if (["string", "preamble", "comment"].includes(entryType)) {
      let depth = 1;
      while (pos < stripped.length && depth > 0) {
        if (stripped[pos] === "{") depth++;
        else if (stripped[pos] === "}") depth--;
        pos++;
      }
      continue;
    }

    const commaPos = stripped.indexOf(",", pos);
    if (commaPos === -1) {
      pos++;
      continue;
    }
    const entryKey = stripped.slice(pos, commaPos).trim();
    if (!entryKey) {
      pos++;
      continue;
    }
    pos = commaPos + 1;

    const fields: Record<string, string> = {};

    while (pos < stripped.length) {
      while (pos < stripped.length && /\s/.test(stripped.charAt(pos))) pos++;
      if (pos >= stripped.length) break;
      if (stripped[pos] === "}") {
        pos++;
        break;
      }

      const nameRegex = /(\w+)\s*=\s*/iy;
      nameRegex.lastIndex = pos;
      const nameMatch = nameRegex.exec(stripped);
      if (!nameMatch) {
        pos++;
        continue;
      }

      const fieldName = nameMatch[1]!.toLowerCase();
      pos += nameMatch[0].length;

      let value = "";
      if (stripped[pos] === "{") {
        const result = skipBraceValue(stripped, pos);
        value = result.value;
        pos = result.end;
      } else if (stripped[pos] === '"') {
        const start = ++pos;
        while (pos < stripped.length) {
          if (stripped[pos] === '"' && stripped[pos - 1] !== "\\") break;
          pos++;
        }
        value = stripped.slice(start, pos).trim();
        pos++;
      } else {
        const bareRegex = /(\S+)/iy;
        bareRegex.lastIndex = pos;
        const bare = bareRegex.exec(stripped);
        if (bare) {
          value = bare[1]!;
          pos += bare[1]!.length;
        }
      }

      fields[fieldName] = value;

      while (pos < stripped.length && /\s/.test(stripped.charAt(pos))) pos++;
      if (pos < stripped.length && stripped[pos] === ",") pos++;
    }

    entries.push({
      key: entryKey,
      type: entryType,
      author: fields.author ? latexToText(fields.author) : undefined,
      title: fields.title ? latexToText(fields.title) : undefined,
      journal: fields.journal ? latexToText(fields.journal) : undefined,
      booktitle: fields.booktitle ? latexToText(fields.booktitle) : undefined,
      publisher: fields.publisher ? latexToText(fields.publisher) : undefined,
      year: fields.year,
      volume: fields.volume,
      number: fields.number,
      pages: fields.pages ? fields.pages.replace(/--/g, "–") : undefined,
      doi: fields.doi,
      url: fields.url,
      institution: fields.institution
        ? latexToText(fields.institution)
        : undefined,
      edition: fields.edition,
      note: fields.note ? latexToText(fields.note) : undefined,
    });
  }

  return entries;
}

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
