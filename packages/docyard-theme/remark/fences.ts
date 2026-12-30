/** A run of markdown lines that is either fenced-code or regular prose. */
export interface FenceSegment {
  code: boolean;
  text: string;
}

const FENCE_RE = /^\s{0,3}(`{3,}|~{3,})/;

/**
 * Split markdown into ordered segments, separating fenced code blocks
 * (``` or ~~~, with optional info strings) from prose, so raw text
 * transforms can skip code. Joining segment texts with "\n" reproduces the
 * input exactly. An unterminated fence runs to the end as code.
 */
export function splitFences(markdown: string): FenceSegment[] {
  const segments: FenceSegment[] = [];
  let buf: string[] = [];
  let fence: string | null = null;

  const flush = (code: boolean) => {
    if (buf.length) {
      segments.push({ code, text: buf.join("\n") });
      buf = [];
    }
  };

  for (const line of markdown.split("\n")) {
    const m = FENCE_RE.exec(line);
    if (fence === null) {
      if (m) {
        flush(false);
        fence = m[1] ?? "";
      }
      buf.push(line);
    } else {
      buf.push(line);
      // Closing fence: same character, at least as long, nothing after it.
      if (
        m &&
        m[1]?.[0] === fence[0] &&
        (m[1]?.length ?? 0) >= fence.length &&
        line.trim() === m[1]
      ) {
        flush(true);
        fence = null;
      }
    }
  }
  flush(fence !== null);
  return segments;
}

/**
 * Languages we render using a close relative's Shiki grammar because Shiki
 * ships none of their own. CUDA is C++ with extra keywords, so `cuda`/`cu`
 * fences are highlighted as C++ — far better than the plain-text fallback an
 * unknown language would get. `c++` is a name of the C++ grammar with no
 * module of its own to list (see nitro/highlightLangs.ts). Keyed by lowercased
 * fence-info language token.
 */
export const FENCE_LANG_ALIASES: Record<string, string> = {
  cuda: "cpp",
  cu: "cpp",
  "c++": "cpp",
};

/** Opening fence with a leading language token: indent, ticks, gap, language. */
const FENCE_LANG_RE = /^(\s{0,3})(`{3,}|~{3,})(\s*)([^\s`{]+)/;

/**
 * Rewrite the language token of opening code fences per `aliases` (e.g.
 * `cuda` → `cpp`), leaving fence bodies, info-string metadata, and prose
 * untouched. Shiki resolves highlighting by grammar name, so an alias is the
 * only way to color a language whose grammar it does not bundle.
 */
export function aliasFenceLanguages(
  markdown: string,
  aliases: Record<string, string> = FENCE_LANG_ALIASES,
): string {
  let fence: string | null = null;

  return markdown
    .split("\n")
    .map((line) => {
      const m = FENCE_RE.exec(line);
      if (fence === null) {
        if (!m) return line;
        fence = m[1] ?? "";
        // Opening fence: rewrite only the leading language token, preserving
        // any trailing metadata (e.g. `title=`, a filename).
        return line.replace(
          FENCE_LANG_RE,
          (full, indent, ticks, gap, lang: string) => {
            const alias = aliases[lang.toLowerCase()];
            return alias ? `${indent}${ticks}${gap}${alias}` : full;
          },
        );
      }
      // Inside a fence: only a matching closing fence ends it.
      if (
        m &&
        m[1]?.[0] === fence[0] &&
        (m[1]?.length ?? 0) >= fence.length &&
        line.trim() === m[1]
      ) {
        fence = null;
      }
      return line;
    })
    .join("\n");
}

/** Apply `transform` to prose segments only, leaving fenced code verbatim. */
export function mapProse(
  markdown: string,
  transform: (text: string) => string,
): string {
  return splitFences(markdown)
    .map((seg) => (seg.code ? seg.text : transform(seg.text)))
    .join("\n");
}
