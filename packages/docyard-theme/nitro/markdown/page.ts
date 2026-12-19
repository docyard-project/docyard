// A stored content page as one Markdown document: its title, its
// description, the line of an archived site version, and the data its
// template shows before the body, in the order the HTML page shows them.
import type { Blockquote, Heading, PhrasingContent, Root } from "mdast";
import {
  isAutoDerivedDescription,
  type MinimarkChild,
} from "../../app/utils/leadParagraph";
import { resolvePageType, type PageType } from "../../app/utils/pageType";
import { bodyToMdast, mdastToMarkdown, type ConvertContext } from "./content";
import {
  citationFence,
  contactList,
  heroNodes,
  lineList,
  link,
  linkList,
  paragraph,
  record,
  records,
  strong,
  teamList,
  text,
  textOf,
  timelineList,
  type Fields,
  type FlowContent,
} from "./handlers";
import { flatFrontmatter } from "./settings";

export interface StoredPage {
  path: string;
  title?: string;
  description?: string;
  seo?: { title?: string; description?: string };
  body?: { value: MinimarkChild[] };
  meta?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface PageContext extends ConvertContext {
  // appConfig.docyard.pages
  pages: Record<string, PageType> | undefined;
  // appConfig.docyard.name
  siteName: string;
  // appConfig.docyard.repoUrl
  repoUrl: string;
  // The first navigation entry (firstNavigationPath), for the landing
  // page's "Get started".
  firstPagePath: string | null;
  // appConfig.docyard.authors
  authors: Record<string, { name: string; avatar?: string }>;
  // Set for a page of a past site version: its slug, and the page of the
  // current version the banner links to, before ctx.link.
  archived: { slug: string; latestPath: string } | null;
}

// What a template writes: the title, the quote under it, and the nodes
// between the archived line and the body. Every template shows its data
// before the body.
interface Template {
  title: string;
  quote?: string;
  before: FlowContent[];
}

export function pageToMarkdown(page: StoredPage, ctx: PageContext): string {
  const fm = flatFrontmatter(page);
  // The page header shows the page title; the landing page and a paper
  // choose their own.
  const title = page.title ?? "";
  const description = page.seo?.description || page.description;
  const visibleDescription = isAutoDerivedDescription(page.body, description)
    ? undefined
    : description;
  const type = resolvePageType(
    page.path,
    typeof fm.type === "string" ? fm.type : undefined,
    ctx.pages,
  );
  const body = bodyToMdast(page.body?.value ?? [], ctx)
    .children as FlowContent[];
  // A paper template shows for any `paper`, as on the HTML page; its fields
  // are read where they have the shape the template reads.
  const paper = fm.paper ? (record(fm.paper) ?? {}) : undefined;

  // A notebook's first cell holds its title, as on the HTML page.
  if (page.path !== "/" && !isTemplated(type, paper) && fm.notebook === true) {
    const at = body[0]?.type === "heading" && body[0].depth === 1 ? 1 : 0;
    body.splice(at, 0, ...archivedLine(ctx));
    return write(body);
  }

  const template =
    page.path === "/" && !(type === "paper" && paper)
      ? landing(page.seo?.title || title, fm, visibleDescription, ctx)
      : typed(type, title, fm, paper, visibleDescription, ctx);
  return write([
    { type: "heading", depth: 1, children: [text(template.title)] } as Heading,
    ...(template.quote ? [quote(template.quote)] : []),
    ...archivedLine(ctx),
    ...template.before,
    ...body,
  ]);
}

// The page types with a template of their own; any other page is a docs
// page, as is a paper without `paper` data.
function isTemplated(type: PageType, paper: Fields | undefined): boolean {
  if (type === "paper") return Boolean(paper);
  return ["blog-post", "legal", "contact", "about"].includes(type);
}

function typed(
  type: PageType,
  title: string,
  fm: Record<string, unknown>,
  paper: Fields | undefined,
  description: string | undefined,
  ctx: PageContext,
): Template {
  if (type === "paper" && paper) {
    return paperTemplate(title, paper, description, ctx);
  }
  switch (type) {
    case "blog-post":
      return { title, quote: description, before: blogPostLine(fm, ctx) };
    case "legal":
      return {
        title,
        quote: description,
        before:
          typeof fm.lastUpdated === "string"
            ? [paragraph(`Last updated: ${fm.lastUpdated}`)]
            : [],
      };
    case "about": {
      // The header (lead and links), the team, and the history.
      const hero = record(fm.hero) ?? {};
      const team = teamList(fm.team, ctx.link);
      const timeline = timelineList(fm.timeline);
      return {
        title,
        quote: textOf(hero.lead) ?? description,
        before: [
          ...linkList(hero.links, ctx.link),
          ...(team.length > 0 ? [heading2("Team"), ...team] : []),
          ...(timeline.length > 0 ? [heading2("History"), ...timeline] : []),
        ],
      };
    }
    case "contact":
      // The contact card.
      return {
        title,
        quote: description,
        before: contactList(fm.contact, ctx.link),
      };
    default:
      return { title, quote: description, before: [] };
  }
}

// "<date> · <author> · #tag #tag", as the post's byline and tags.
function blogPostLine(
  fm: Record<string, unknown>,
  ctx: PageContext,
): FlowContent[] {
  const author =
    typeof fm.author === "string"
      ? ctx.authors[fm.author]?.name
      : textOf(record(fm.author)?.name);
  const tags = Array.isArray(fm.tags)
    ? fm.tags.map((tag) => `#${String(tag)}`).join(" ")
    : "";
  const line = [typeof fm.date === "string" ? fm.date : "", author, tags]
    .filter(Boolean)
    .join(" · ");
  return line ? [paragraph(line)] : [];
}

// The header (venue and date, which the HTML shows above the title, then
// the authors and links), then the abstract and the citation.
function paperTemplate(
  pageTitle: string,
  paper: Fields,
  description: string | undefined,
  ctx: PageContext,
): Template {
  const before: FlowContent[] = [];
  const where = [textOf(paper.venue), textOf(paper.date)]
    .filter(Boolean)
    .join(" · ");
  if (where) before.push(paragraph(where));
  const authors = records(paper.authors)
    .flatMap((a) => textOf(a.name) || [])
    .join(", ");
  if (authors) before.push(paragraph(authors));
  before.push(...linkList(paper.links, ctx.link));
  const abstract = textOf(paper.abstract);
  if (abstract) before.push(heading2("Abstract"), paragraph(abstract));
  const citation = citationFence(paper.citation);
  if (citation) before.push(citation);
  return {
    title: textOf(paper.title) || pageTitle,
    quote: description,
    before,
  };
}

// The hero (eyebrow, lead, links, terminal, and the rest of what it shows)
// and the features. The lead stands in for the description, as on the page.
function landing(
  title: string,
  fm: Record<string, unknown>,
  description: string | undefined,
  ctx: PageContext,
): Template {
  const hero = record(fm.hero) ?? {};
  const before: FlowContent[] = [];
  if (hero.variant !== "none") {
    before.push(
      ...heroNodes(
        {
          eyebrow: textOf(hero.eyebrow) || ctx.siteName,
          lead: textOf(hero.lead) || description,
          badge: hero.badge,
          specs: hero.specs,
          links:
            Array.isArray(hero.links) && hero.links.length > 0
              ? hero.links
              : landingLinks(ctx),
          terminal: hero.terminal,
          image: hero.image,
        },
        ctx.link,
      ),
    );
  }
  before.push(
    ...lineList(
      records(fm.features).map((feature): PhrasingContent[] => {
        const about = textOf(feature.description);
        return [
          strong(textOf(feature.name) ?? ""),
          ...(about ? [text(`: ${about}`)] : []),
        ];
      }),
    ),
  );
  return { title, before };
}

// The landing page's links when its hero names none: "Get started" to the
// first page, and the repository.
function landingLinks(ctx: PageContext): Fields[] {
  const links: Fields[] = [];
  if (ctx.firstPagePath) {
    links.push({ label: "Get started", to: ctx.firstPagePath });
  }
  if (ctx.repoUrl) links.push({ label: "GitHub", to: ctx.repoUrl });
  return links;
}

// The banner of a past site version.
function archivedLine(ctx: PageContext): FlowContent[] {
  if (!ctx.archived) return [];
  return [
    paragraph([
      text("You are viewing archived docs for "),
      strong(ctx.archived.slug),
      text(". "),
      link(ctx.link(ctx.archived.latestPath), "View latest"),
    ]),
  ];
}

function quote(value: string): Blockquote {
  return { type: "blockquote", children: [paragraph(value)] };
}

function heading2(value: string): Heading {
  return { type: "heading", depth: 2, children: [text(value)] };
}

function write(children: FlowContent[]): string {
  return mdastToMarkdown({ type: "root", children } as Root);
}
