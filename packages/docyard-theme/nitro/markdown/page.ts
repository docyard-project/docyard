// A stored content page as one Markdown document: its title, its
// description, the line of an archived site version, and the data its
// template shows around the body, in the template's order.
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

// What a template writes: the quote under the title, and the nodes before
// and after the body.
interface Template {
  quote?: string;
  before: FlowContent[];
  after: FlowContent[];
}

export function pageToMarkdown(page: StoredPage, ctx: PageContext): string {
  const fm = flatFrontmatter(page);
  const title = page.seo?.title || page.title || "";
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
      ? landing(fm, visibleDescription, ctx)
      : typed(type, fm, paper, visibleDescription, ctx);
  return write([
    { type: "heading", depth: 1, children: [text(title)] } as Heading,
    ...(template.quote ? [quote(template.quote)] : []),
    ...archivedLine(ctx),
    ...template.before,
    ...body,
    ...template.after,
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
  fm: Record<string, unknown>,
  paper: Paper | undefined,
  description: string | undefined,
  ctx: PageContext,
): Template {
  if (type === "paper" && paper) return paperTemplate(paper, description, ctx);
  switch (type) {
    case "blog-post":
      return {
        quote: description,
        before: blogPostLine(fm, ctx),
        after: [],
      };
    case "legal":
      return {
        quote: description,
        before:
          typeof fm.lastUpdated === "string"
            ? [paragraph(`Last updated: ${fm.lastUpdated}`)]
            : [],
        after: [],
      };
    case "about": {
      const hero = (fm.hero ?? {}) as HeroData;
      const team = (fm.team ?? []) as TeamMember[];
      const timeline = (fm.timeline ?? []) as Milestone[];
      return {
        quote: hero.lead ?? description,
        before: [],
        after: [
          ...linkList(hero.links ?? [], ctx.link),
          ...(team.length > 0
            ? [heading2("Team"), ...teamList(team, ctx.link)]
            : []),
          ...(timeline.length > 0
            ? [heading2("Timeline"), ...timelineList(timeline)]
            : []),
        ],
      };
    }
    case "contact":
      return {
        quote: description,
        before: [],
        after: fm.contact ? contactList(fm.contact as Contact, ctx.link) : [],
      };
    default:
      return { quote: description, before: [], after: [] };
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

// Authors, venue and date, the abstract, and the links before the body; the
// citation after it.
function paperTemplate(
  paper: Paper,
  description: string | undefined,
  ctx: PageContext,
): Template {
  const before: FlowContent[] = [];
  const authors = (paper.authors ?? []).map((a) => a.name).join(", ");
  if (authors) before.push(paragraph(authors));
  const where = [paper.venue, paper.date].filter(Boolean).join(" · ");
  if (where) before.push(paragraph(where));
  if (paper.abstract) {
    before.push(heading2("Abstract"), paragraph(paper.abstract));
  }
  before.push(...linkList(paper.links ?? [], ctx.link));
  const citation = paper.citation ? citationFence(paper.citation) : undefined;
  return { quote: description, before, after: citation ? [citation] : [] };
}

// The hero (eyebrow, lead, links, terminal, and the rest of what it shows)
// and the features. The lead stands in for the description, as on the page.
function landing(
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
  return { before, after: [] };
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
