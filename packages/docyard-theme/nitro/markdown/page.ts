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
  strong,
  teamList,
  text,
  timelineList,
  type CitationData,
  type Contact,
  type FlowContent,
  type HeroData,
  type HeroLink,
  type Milestone,
  type TeamMember,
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

interface Paper {
  title?: string;
  authors?: { name: string }[];
  venue?: string;
  date?: string;
  abstract?: string;
  links?: HeroLink[];
  citation?: CitationData;
}

interface LandingHero extends HeroData {
  variant?: string;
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
  const paper = fm.paper as Paper | undefined;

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
function isTemplated(type: PageType, paper: Paper | undefined): boolean {
  if (type === "paper") return Boolean(paper);
  return ["blog-post", "legal", "contact", "about"].includes(type);
}

function typed(
  type: PageType,
  title: string,
  fm: Record<string, unknown>,
  paper: Paper | undefined,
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
      const hero = (fm.hero ?? {}) as HeroData;
      const team = (fm.team ?? []) as TeamMember[];
      const timeline = (fm.timeline ?? []) as Milestone[];
      return {
        title,
        quote: hero.lead ?? description,
        before: [
          ...linkList(hero.links ?? [], ctx.link),
          ...(team.length > 0
            ? [heading2("Team"), ...teamList(team, ctx.link)]
            : []),
          ...(timeline.length > 0
            ? [heading2("History"), ...timelineList(timeline)]
            : []),
        ],
      };
    }
    case "contact":
      // The contact card.
      return {
        title,
        quote: description,
        before: fm.contact ? contactList(fm.contact as Contact, ctx.link) : [],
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
      : (fm.author as { name?: string } | undefined)?.name;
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
  paper: Paper,
  description: string | undefined,
  ctx: PageContext,
): Template {
  const before: FlowContent[] = [];
  const where = [paper.venue, paper.date].filter(Boolean).join(" · ");
  if (where) before.push(paragraph(where));
  const authors = (paper.authors ?? []).map((a) => a.name).join(", ");
  if (authors) before.push(paragraph(authors));
  before.push(...linkList(paper.links ?? [], ctx.link));
  if (paper.abstract) {
    before.push(heading2("Abstract"), paragraph(paper.abstract));
  }
  const citation = paper.citation ? citationFence(paper.citation) : undefined;
  if (citation) before.push(citation);
  return { title: paper.title || pageTitle, quote: description, before };
}

// The hero (eyebrow, lead, links, terminal, and the rest of what it shows)
// and the features. The lead stands in for the description, as on the page.
function landing(
  title: string,
  fm: Record<string, unknown>,
  description: string | undefined,
  ctx: PageContext,
): Template {
  const hero = (fm.hero ?? {}) as LandingHero;
  const features = (fm.features ?? []) as {
    name?: string;
    description?: string;
  }[];
  const before: FlowContent[] = [];
  if (hero.variant !== "none") {
    before.push(
      ...heroNodes(
        {
          eyebrow: hero.eyebrow || ctx.siteName,
          lead: hero.lead || description,
          badge: hero.badge,
          specs: hero.specs,
          links: hero.links?.length ? hero.links : landingLinks(ctx),
          terminal: hero.terminal,
          image: hero.image,
        },
        ctx.link,
      ),
    );
  }
  before.push(
    ...lineList(
      features.map((feature): PhrasingContent[] => [
        strong(feature.name ?? ""),
        ...(feature.description ? [text(`: ${feature.description}`)] : []),
      ]),
    ),
  );
  return { title, before };
}

// The landing page's links when its hero names none: "Get started" to the
// first page, and the repository.
function landingLinks(ctx: PageContext): HeroLink[] {
  const links: HeroLink[] = [];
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
