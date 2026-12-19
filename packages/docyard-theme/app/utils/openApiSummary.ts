import type {
  DocyardFile,
  DocyardHttpMethod,
  DocyardSecurityScheme,
} from "../types/docyard-api";
import { idSlug } from "./apiId";
import { apiLinkHref, cardAnchor, type ApiMount } from "./apiRoute";

/** One operation in the server-rendered summary. */
export interface OpenApiOperationRow {
  id: string;
  method: DocyardHttpMethod;
  route: string;
  operationId?: string;
  /** One line of inline Markdown. */
  summary?: string;
  deprecated: boolean;
  /**
   * Fragment of the viewer's own anchor for the operation, without "#". Empty
   * on a webhook, whose anchor the viewer builds from the webhook's own name:
   * its link is the item's page.
   */
  hash: string;
  /** The operation is a webhook of an OpenAPI 3.1 file. */
  webhook: boolean;
  /** The operation's own page below the API. */
  href: string;
  /**
   * The row's id, on the listing under the operation's own tag (see
   * cardAnchor): where links to an operation lead when its tag has no page.
   */
  anchor?: string;
}

/**
 * Operations of one tag; the group of untagged operations has no name, and the
 * group of webhooks is marked.
 */
export interface OpenApiGroup {
  name: string;
  /** The group holds the file's webhooks. */
  webhooks?: boolean;
  /** Block Markdown. */
  description?: string;
  /**
   * The heading's id, for a tag of the file (see cardAnchor): where links to
   * the tag lead when it has no page.
   */
  anchor?: string;
  operations: OpenApiOperationRow[];
}

/** What the overview shows beyond the file's own metadata. */
export interface OpenApiOverview {
  /** The spec's `info.description` as block Markdown. */
  description?: string;
  groups: OpenApiGroup[];
}

/**
 * The slug the viewer gives a tag in its anchors: lower case, anything but
 * letters, marks, digits, spaces, "_" and "-" dropped, runs of spaces,
 * "_", and "-" joined into one "-".
 */
export function tagSlug(name: string): string {
  return name
    .normalize("NFC")
    .toLowerCase()
    .replace(/[^\p{L}\p{M}\p{N}\s_-]/gu, "")
    .replace(/[\s_-]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 255);
}

/**
 * The viewer's anchor for an operation (single-document form, without "#"):
 * `tag/<tag slug>/<METHOD><route>`, or `<METHOD><route>` when untagged.
 */
export function operationHash(
  method: string,
  route: string,
  tag?: string,
): string {
  const op = `${method.toUpperCase()}${route}`;
  return tag ? `tag/${tagSlug(tag)}/${op}` : op;
}

/** The heading of the group that lists a file's webhooks. */
export const WEBHOOKS_GROUP = "Webhooks";

/**
 * Group a file's operations by tag. The tags come in file order, then the
 * untagged operations, then the webhooks. An operation with several tags
 * (`http.tags`) is listed under each of them; it still has one page. Links
 * lead into the pages at `mount`.
 */
export function buildOpenApiOverview(
  file: DocyardFile,
  mount: ApiMount,
): OpenApiOverview {
  const root = file.items.find((it) => it.id === file.root);
  const byId = new Map(file.items.map((it) => [it.id, it]));
  const tagged = new Map<string, OpenApiGroup>();
  for (const item of file.items) {
    if (item.kind === "module" && item.subkind === "tag") {
      const group: OpenApiGroup = {
        name: item.name,
        anchor: cardAnchor(idSlug(item.id)),
        operations: [],
      };
      if (item.description) group.description = item.description;
      tagged.set(item.name, group);
    }
  }
  const untagged: OpenApiGroup = { name: "", operations: [] };
  const webhooks: OpenApiGroup = {
    name: WEBHOOKS_GROUP,
    webhooks: true,
    operations: [],
  };

  for (const item of file.items) {
    if (item.kind !== "operation" || !item.http) continue;
    const webhook = byId.get(item.parent ?? "")?.subkind === "webhooks";
    const parentTag = item.parent ? byId.get(item.parent) : undefined;
    const names = webhook
      ? []
      : item.http.tags?.length
        ? item.http.tags
        : parentTag?.subkind === "tag"
          ? [parentTag.name]
          : [];
    const targets = webhook
      ? [webhooks]
      : names.length
        ? names.map((name) => {
            let group = tagged.get(name);
            if (!group) {
              group = { name, operations: [] };
              tagged.set(name, group);
            }
            return group;
          })
        : [untagged];
    for (const group of targets) {
      const row: OpenApiOperationRow = {
        id: item.id,
        method: item.http.method,
        route: item.http.route,
        deprecated: item.deprecated !== undefined,
        hash: webhook
          ? ""
          : operationHash(
              item.http.method,
              item.http.route,
              group.name || undefined,
            ),
        webhook,
        href: apiLinkHref(mount, item.id),
      };
      if (
        !webhook &&
        parentTag?.subkind === "tag" &&
        group.name === parentTag.name
      ) {
        row.anchor = cardAnchor(idSlug(item.id));
      }
      if (item.http.operationId) row.operationId = item.http.operationId;
      if (item.summary) row.summary = item.summary;
      group.operations.push(row);
    }
  }

  const overview: OpenApiOverview = {
    groups: [...tagged.values(), untagged, webhooks].filter(
      (group) => group.operations.length > 0,
    ),
  };
  if (root?.description) overview.description = root.description;
  return overview;
}

/**
 * Every Markdown string the overview page shows: the spec's description,
 * each group's description, each operation's summary, and each security
 * scheme's description. The page parses them together with its other prose.
 */
export function openApiProse(
  overview: OpenApiOverview | null,
  schemes: readonly DocyardSecurityScheme[] | undefined,
): string[] {
  const out = new Set<string>();
  if (overview?.description) out.add(overview.description);
  for (const group of overview?.groups ?? []) {
    if (group.description) out.add(group.description);
    for (const op of group.operations) if (op.summary) out.add(op.summary);
  }
  for (const scheme of schemes ?? []) {
    if (scheme.description) out.add(scheme.description);
  }
  return [...out];
}

/** One line naming how a security scheme authenticates. */
export function describeSecurityScheme(scheme: DocyardSecurityScheme): string {
  switch (scheme.type) {
    case "apiKey":
      return `API key in the ${scheme.in ?? "request"}${
        scheme.parameter ? ` (${scheme.parameter})` : ""
      }`;
    case "http":
      return `HTTP ${scheme.scheme ?? "authentication"}${
        scheme.bearerFormat ? ` (${scheme.bearerFormat})` : ""
      }`;
    case "oauth2": {
      const flows = (scheme.flows ?? []).map((f) => f.type);
      return flows.length ? `OAuth 2.0 (${flows.join(", ")})` : "OAuth 2.0";
    }
    case "openIdConnect":
      return "OpenID Connect";
    case "mutualTLS":
      return "Mutual TLS";
  }
}

/** The OAuth scopes a scheme offers, flattened and without repeats. */
export function schemeScopes(scheme: DocyardSecurityScheme): string[] {
  const names = new Set<string>();
  for (const flow of scheme.flows ?? []) {
    for (const scope of flow.scopes ?? []) names.add(scope.name);
  }
  return [...names];
}

export interface ViewerOptions {
  specUrl: string;
  dark: boolean;
  /** Whether the spec declares servers a request could be sent to. */
  testRequest: boolean;
}

/**
 * Configuration of the embedded viewer. The site supplies the sidebar,
 * search, and color mode, so the viewer shows none of its own; its colors
 * come from site tokens (see DocsOpenApi) rather than a bundled theme.
 */
export function openApiViewerConfig(options: ViewerOptions) {
  return {
    url: options.specUrl,
    layout: "modern" as const,
    theme: "none" as const,
    darkMode: options.dark,
    forceDarkModeState: options.dark ? ("dark" as const) : ("light" as const),
    hideDarkModeToggle: true,
    showSidebar: false,
    hideSearch: true,
    hideTestRequestButton: !options.testRequest,
    documentDownloadType: "none" as const,
    hideClientButton: !options.testRequest,
    showOperationId: true,
    expandAllModelSections: true,
    defaultOpenAllTags: true,
    withDefaultFonts: false,
    telemetry: false,
    showDeveloperTools: "never" as const,
    // The AI chat and MCP integrations need hosted Scalar services.
    agent: { disabled: true },
    mcp: { disabled: true },
    generateTagSlug: ({ name }: { name?: string }) => tagSlug(name ?? ""),
    // The site owns the document title. The server, where the Markdown of
    // an API page reads this module too, has no document.
    setPageTitle: () =>
      (globalThis as { document?: { title: string } }).document?.title ?? "",
  };
}
