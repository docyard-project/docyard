import type { DocyardParam } from "../types/docyard-api";

export interface ParamBadge {
  label: string;
  tone: "neutral" | "primary" | "warning" | "muted";
}

/** The parameter's name as a signature writes it: `*args`, `**options`. */
export function paramName(param: Pick<DocyardParam, "name" | "kind">): string {
  if (param.kind === "var-positional") return `*${param.name}`;
  if (param.kind === "var-keyword") return `**${param.name}`;
  return param.name;
}

/**
 * What to say about a parameter beside its name: where an operation takes it,
 * how a caller must pass it, and whether it may be left out. A parameter with
 * a default is optional, and a variadic one is never required, so neither
 * says so.
 */
export function paramBadges(param: DocyardParam): ParamBadge[] {
  const badges: ParamBadge[] = [];
  if (param.in) badges.push({ label: param.in, tone: "primary" });
  if (param.kind === "positional-only")
    badges.push({ label: "positional-only", tone: "muted" });
  if (param.kind === "keyword-only" && !param.in) {
    badges.push({ label: "keyword-only", tone: "muted" });
  }
  const variadic =
    param.kind === "var-positional" || param.kind === "var-keyword";
  if (param.optional && param.default === undefined) {
    badges.push({ label: "optional", tone: "muted" });
  } else if (
    !param.optional &&
    !variadic &&
    (param.in || param.kind === "prop")
  ) {
    badges.push({ label: "required", tone: "warning" });
  }
  return badges;
}
