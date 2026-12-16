import { describe, it, expect, afterEach } from "vitest";
import { parse } from "yaml";
import { defu } from "defu";
import {
  readFileSync,
  mkdtempSync,
  mkdirSync,
  writeFileSync,
  rmSync,
  readdirSync,
} from "node:fs";
import { dirname, join } from "node:path";
import { tmpdir } from "node:os";
import {
  generateCss,
  listPresets,
  parseFrontmatter as parseFrontmatterWith,
  readDesignFile,
  readSiblingExtraCss as resolveSiblingExtraCss,
  readSiteCss,
  resolveExtends,
  validateTokens,
} from "../../modules/runtime/utils/design-tokens";

const parseFrontmatter = (content: string): Record<string, unknown> =>
  parseFrontmatterWith(content, parse);

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe("parseFrontmatter", () => {
  it("parses valid YAML frontmatter with hue correctly", () => {
    const md = "---\ncolors:\n  primary:\n    docyardHue: 155\n---";
    const res = parseFrontmatter(md);
    const colors = res.colors as Record<string, Record<string, number>>;
    expect(colors.primary.docyardHue).toBe(155);
  });

  it("returns empty object when no frontmatter delimiter is found", () => {
    const md = "# Just some markdown\nNo frontmatter here.";
    expect(parseFrontmatter(md)).toEqual({});
  });

  it("returns empty object when YAML result is not a plain object (array)", () => {
    // YAML that produces an array at top level
    const md = "---\n- item1\n- item2\n---";
    expect(parseFrontmatter(md)).toEqual({});
  });

  it("returns empty object when YAML result is a scalar (string)", () => {
    const md = "---\njust a string\n---";
    expect(parseFrontmatter(md)).toEqual({});
  });

  it("returns empty object when YAML result is null", () => {
    const md = "---\nnull\n---";
    expect(parseFrontmatter(md)).toEqual({});
  });

  it("handles CRLF line endings in frontmatter", () => {
    const md = "---\r\ncolors:\r\n  primary:\r\n    docyardHue: 200\r\n---";
    const res = parseFrontmatter(md);
    const colors = res.colors as Record<string, Record<string, number>>;
    expect(colors.primary.docyardHue).toBe(200);
  });

  it("throws on malformed YAML", () => {
    // Tabs in YAML indentation cause parse errors
    const md = "---\nkey:\n\t- bad\n---";
    expect(() => parseFrontmatter(md)).toThrow();
  });
});

describe("validateTokens – hue validation", () => {
  it("accepts valid hue in primary slot (0)", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: 0 } } }),
    ).not.toThrow();
  });

  it("accepts valid hue in primary slot (360)", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: 360 } } }),
    ).not.toThrow();
  });

  it("accepts valid hue in primary slot (155)", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: 155 } } }),
    ).not.toThrow();
  });

  it("throws when hue is above 360", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: 400 } } }),
    ).toThrow("Invalid color token");
  });

  it("throws when hue is negative", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: -1 } } }),
    ).toThrow("Invalid color token");
  });

  it("throws when hue is NaN string", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: "notanumber" } } }),
    ).toThrow("Invalid color token");
  });

  it("throws when hue is a boolean", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: true } } }),
    ).toThrow();
  });

  it("throws when hue is an array", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: [120] } } }),
    ).toThrow();
  });

  it("skips undefined hue without throwing", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: undefined } } }),
    ).not.toThrow();
  });

  it("skips null hue without throwing", () => {
    expect(() =>
      validateTokens({ colors: { primary: { docyardHue: null } } }),
    ).not.toThrow();
  });

  it("validates hue in all named color slots", () => {
    for (const slot of ["secondary", "tertiary", "quaternary"]) {
      expect(() =>
        validateTokens({ colors: { [slot]: { docyardHue: 999 } } }),
      ).toThrow("Invalid color token");
    }
  });

  it("validates status sub-slots", () => {
    for (const slot of ["info", "success", "warning", "error"]) {
      expect(() =>
        validateTokens({
          colors: { status: { [slot]: { docyardHue: 999 } } },
        }),
      ).toThrow("Invalid color token");
    }
  });
});

describe("validateTokens – hex validation", () => {
  it("accepts a valid 6-digit hex", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: "#aabbcc" } } }),
    ).not.toThrow();
  });

  it("accepts a valid 3-digit hex", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: "#abc" } } }),
    ).not.toThrow();
  });

  it("accepts a valid 8-digit hex (with alpha)", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: "#aabbccdd" } } }),
    ).not.toThrow();
  });

  it("throws on invalid hex without leading #", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: "aabbcc" } } }),
    ).toThrow("Invalid color token");
  });

  it("throws on invalid hex with wrong length", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: "#aabbc" } } }),
    ).toThrow("Invalid color token");
  });

  it("throws when hex is a number instead of string", () => {
    expect(() =>
      validateTokens({ colors: { primary: { hex: 0xaabbcc } } }),
    ).toThrow("Invalid color token");
  });
});

describe("validateTokens – structural guards", () => {
  it("throws when colors is an array instead of object", () => {
    expect(() => validateTokens({ colors: ["primary"] })).toThrow(
      'colors" must be an object',
    );
  });

  it("throws when a color slot is not an object", () => {
    expect(() => validateTokens({ colors: { primary: "blue" } })).toThrow(
      "must be an object",
    );
  });

  it("accepts tokens with no colors key", () => {
    expect(() => validateTokens({})).not.toThrow();
  });
});

describe("defu – deep merge user tokens over defaults", () => {
  it("user hue overrides default hue", () => {
    const defaults = { colors: { primary: { docyardHue: 200 } } };
    const user = { colors: { primary: { docyardHue: 42 } } };
    const merged = defu(user, defaults) as Record<
      string,
      Record<string, Record<string, number>>
    >;
    expect(merged.colors.primary.docyardHue).toBe(42);
  });

  it("missing user key falls back to default", () => {
    const defaults = {
      colors: { primary: { docyardHue: 200 }, secondary: { docyardHue: 100 } },
    };
    const user = { colors: { primary: { docyardHue: 42 } } };
    const merged = defu(user, defaults) as Record<
      string,
      Record<string, Record<string, number>>
    >;
    // user provided primary; secondary should come from defaults
    expect(merged.colors.secondary.docyardHue).toBe(100);
  });

  it("user can add new top-level token key not present in defaults", () => {
    const defaults = { colors: { primary: { docyardHue: 200 } } };
    const user = { ui: { radius: "8px" } };
    const merged = defu(user, defaults) as Record<
      string,
      Record<string, Record<string, unknown>>
    >;
    expect((merged.ui as unknown as Record<string, string>).radius).toBe("8px");
    expect(
      (merged.colors as Record<string, Record<string, number>>).primary
        .docyardHue,
    ).toBe(200);
  });
});

describe("generateCss", () => {
  it("produces expected :root block with CSS custom properties", () => {
    const tokens = {
      colors: {
        primary: { docyardHue: 155 },
        secondary: { docyardHue: 230 },
      },
    };
    const css = generateCss(tokens);
    expect(css).toContain(":root {");
    expect(css).toContain("--color-primary-hue: 155;");
    expect(css).toContain("--color-secondary-hue: 230;");
    expect(css).toContain("}");
  });

  it("includes hex variable when hex token is provided", () => {
    const tokens = { colors: { primary: { hex: "#aabbcc" } } };
    const css = generateCss(tokens);
    expect(css).toContain("--color-primary-hex: #aabbcc;");
  });

  it("includes status hue variables", () => {
    const tokens = {
      colors: {
        status: { info: { docyardHue: 210 }, error: { docyardHue: 0 } },
      },
    };
    const css = generateCss(tokens);
    expect(css).toContain("--color-info-hue: 210;");
    expect(css).toContain("--color-error-hue: 0;");
  });

  it("includes typography font variables", () => {
    const tokens = {
      typography: {
        fonts: { display: "Inter", body: "Roboto", mono: "JetBrains Mono" },
      },
    };
    const css = generateCss(tokens);
    expect(css).toContain("--font-display: Inter;");
    expect(css).toContain("--font-sans: Roboto;");
    expect(css).toContain("--font-mono: JetBrains Mono;");
  });

  it("includes the radius variable", () => {
    const tokens = { ui: { radius: "0.5rem" } };
    const css = generateCss(tokens);
    expect(css).toContain("--ui-radius: 0.5rem;");
  });

  it("omits variables for missing optional slots", () => {
    const css = generateCss({});
    expect(css).not.toContain("--color-primary");
    expect(css).not.toContain("--font-display");
    expect(css).not.toContain("--ui-radius");
  });

  it("output starts with the auto-generated comment", () => {
    const css = generateCss({});
    expect(
      css.startsWith("/* Auto-generated by docyard-theme design-md module */"),
    ).toBe(true);
  });
});

describe("validateTokens – surface and chromaScale", () => {
  it("accepts hex surface colors", () => {
    expect(() =>
      validateTokens({
        colors: {
          surface: { light: "#ffffff", dark: "#0a0a0a", slate: "#141414" },
        },
      }),
    ).not.toThrow();
  });

  it("throws when a surface color is not a hex string", () => {
    expect(() =>
      validateTokens({ colors: { surface: { dark: "black" } } }),
    ).toThrow(/colors\.surface\.dark/);
  });

  it("throws when surface is not an object", () => {
    expect(() => validateTokens({ colors: { surface: "#fff" } })).toThrow(
      /"colors\.surface" must be an object/,
    );
  });

  it("accepts a non-negative chromaScale", () => {
    expect(() => validateTokens({ colors: { chromaScale: 0 } })).not.toThrow();
    expect(() =>
      validateTokens({ colors: { chromaScale: 0.85 } }),
    ).not.toThrow();
  });

  it.each([-0.1, "", "abc", true, [1], { v: 1 }])(
    "throws on invalid chromaScale %j",
    (val) => {
      expect(() => validateTokens({ colors: { chromaScale: val } })).toThrow(
        /colors\.chromaScale/,
      );
    },
  );
});

describe("generateCss – surface and chromaScale", () => {
  it("emits --color-surface-* for each provided surface slot", () => {
    const css = generateCss({
      colors: { surface: { light: "#ffffff", slate: "#141414" } },
    });
    expect(css).toContain("--color-surface-light: #ffffff;");
    expect(css).toContain("--color-surface-slate: #141414;");
    expect(css).not.toContain("--color-surface-dark");
  });

  it("emits --chroma-scale, including 0", () => {
    expect(generateCss({ colors: { chromaScale: 0.15 } })).toContain(
      "--chroma-scale: 0.15;",
    );
    expect(generateCss({ colors: { chromaScale: 0 } })).toContain(
      "--chroma-scale: 0;",
    );
  });

  it("omits both when absent", () => {
    const css = generateCss({ colors: { primary: { docyardHue: 1 } } });
    expect(css).not.toContain("--color-surface");
    expect(css).not.toContain("--chroma-scale");
  });
});

describe("shipped DESIGN.md files", () => {
  const themeRoot = join(import.meta.dirname, "../..");
  const designsDir = join(themeRoot, "designs");
  const presets = readdirSync(designsDir, { withFileTypes: true })
    .filter((e) => e.isDirectory())
    .map((e) => e.name);

  it("lists every preset directory as a preset", () => {
    expect(listPresets(designsDir)).toEqual([...presets].sort());
  });

  it.each(presets)(
    "%s: extends the base preset, which extends nothing",
    (name) => {
      const tokens = parseFrontmatter(
        readFileSync(join(designsDir, name, "DESIGN.md"), "utf-8"),
      );
      if (name === "base") expect(tokens).not.toHaveProperty("extends");
      else expect(tokens).toHaveProperty("extends", "base");
    },
  );

  it("finds the built-in presets", () => {
    expect(presets.length).toBeGreaterThan(0);
  });

  it("theme defaults leave surface and chroma to main.css", () => {
    // main.css owns the neutral ground and --chroma-scale: 1; the base
    // DESIGN.md is merged under every site, so setting either here would
    // change the default look for everyone.
    const css = generateCss(
      parseFrontmatter(readFileSync(join(themeRoot, "DESIGN.md"), "utf-8")),
    );
    expect(css).not.toContain("--color-surface");
    expect(css).not.toContain("--chroma-scale");
  });

  it.each(presets)(
    "%s: tokens validate and carry surface + chromaScale",
    (name) => {
      const tokens = parseFrontmatter(
        readFileSync(join(designsDir, name, "DESIGN.md"), "utf-8"),
      );
      expect(() => validateTokens(tokens)).not.toThrow();
      const css = generateCss(tokens);
      expect(css).toMatch(/--chroma-scale: [0-9.]+;/);
      expect(css).toContain("--color-surface-light:");
      expect(css).toContain("--color-surface-dark:");
    },
  );

  it.each(presets)("%s: extra.css does not redefine --chroma-scale", (name) => {
    // The token is the single source; extra.css may still read it via var().
    const extra = readFileSync(join(designsDir, name, "extra.css"), "utf-8");
    expect(extra).not.toMatch(/--chroma-scale\s*:/);
  });
});

describe("readDesignFile", () => {
  const tmpDirs: string[] = [];
  afterEach(() => {
    for (const dir of tmpDirs.splice(0))
      rmSync(dir, { recursive: true, force: true });
  });
  const design = (md: string, css?: string): string => {
    const dir = mkdtempSync(join(tmpdir(), "docyard-design-file-test-"));
    tmpDirs.push(dir);
    writeFileSync(join(dir, "DESIGN.md"), md);
    if (css !== undefined) writeFileSync(join(dir, "extra.css"), css);
    return join(dir, "DESIGN.md");
  };

  it("reads the tokens and the sibling extra.css", () => {
    const path = design("---\nextends: beacon\n---", ".site {}");
    expect(readDesignFile(path, parse)).toEqual({
      tokens: { extends: "beacon" },
      extraCss: ".site {}",
      files: [path, join(dirname(path), "extra.css")],
    });
  });

  it("lists the extra.css it would read even when there is none", () => {
    const path = design("---\nextends: beacon\n---");
    const res = readDesignFile(path, parse);
    expect(res.extraCss).toBe(null);
    expect(res.files).toEqual([path, join(dirname(path), "extra.css")]);
  });

  it("rejects malformed frontmatter instead of falling back to defaults", () => {
    const path = design("---\nkey:\n\t- bad\n---");
    expect(() => readDesignFile(path, parse)).toThrow(path);
  });
});

describe("resolveExtends", () => {
  const tmpDirs: string[] = [];
  afterEach(() => {
    for (const dir of tmpDirs.splice(0))
      rmSync(dir, { recursive: true, force: true });
  });
  // designs/<name>/{DESIGN.md,extra.css}, like the shipped presets.
  const makeDesigns = (
    presets: Record<string, { md: string; css?: string }>,
  ): string => {
    const dir = mkdtempSync(join(tmpdir(), "docyard-designs-test-"));
    tmpDirs.push(dir);
    for (const [name, { md, css }] of Object.entries(presets)) {
      mkdirSync(join(dir, name));
      writeFileSync(join(dir, name, "DESIGN.md"), md);
      if (css !== undefined) writeFileSync(join(dir, name, "extra.css"), css);
    }
    return dir;
  };
  const base = {
    md: "---\ncolors:\n  primary:\n    docyardHue: 10\n  chromaScale: 0.5\n---",
    css: ".base {}",
  };

  it("passes tokens through untouched when nothing is extended", () => {
    const dir = makeDesigns({ base });
    const res = resolveExtends({ colors: { chromaScale: 1 } }, dir, parse);
    expect(res).toEqual({
      tokens: { colors: { chromaScale: 1 } },
      parent: {},
      parentExtraCss: null,
      files: [],
    });
  });

  it("lists every file the presets are read from, present or not", () => {
    // The development server restarts when one of them changes, including
    // an extra.css that is created after it started.
    const dir = makeDesigns({
      base,
      child: { md: "---\nextends: base\n---" },
    });
    expect(resolveExtends({ extends: "child" }, dir, parse).files).toEqual([
      join(dir, "child", "DESIGN.md"),
      join(dir, "child", "extra.css"),
      join(dir, "base", "DESIGN.md"),
      join(dir, "base", "extra.css"),
    ]);
  });

  it("strips a null extends", () => {
    const res = resolveExtends({ extends: null, a: 1 }, makeDesigns({}), parse);
    expect(res.tokens).toEqual({ a: 1 });
  });

  it("loads the preset's tokens and extra.css and strips extends", () => {
    const dir = makeDesigns({ base });
    const res = resolveExtends(
      { extends: "base", colors: { primary: { docyardHue: 200 } } },
      dir,
      parse,
    );
    expect(res.tokens).toEqual({ colors: { primary: { docyardHue: 200 } } });
    expect(res.parent).toEqual({
      colors: { primary: { docyardHue: 10 }, chromaScale: 0.5 },
    });
    expect(res.parentExtraCss).toBe(".base {}");
  });

  it("site tokens win over the preset, which wins over defaults", () => {
    const dir = makeDesigns({ base });
    const res = resolveExtends(
      { extends: "base", colors: { primary: { docyardHue: 200 } } },
      dir,
      parse,
    );
    const defaults = {
      colors: { primary: { docyardHue: 155 }, tertiary: { docyardHue: 75 } },
    };
    const css = generateCss(defu(res.tokens, res.parent, defaults));
    expect(css).toContain("--color-primary-hue: 200;");
    expect(css).toContain("--chroma-scale: 0.5;");
    expect(css).toContain("--color-tertiary-hue: 75;");
  });

  it("returns a null parentExtraCss for a preset without extra.css", () => {
    const dir = makeDesigns({ bare: { md: base.md } });
    expect(resolveExtends({ extends: "bare" }, dir, parse).parentExtraCss).toBe(
      null,
    );
  });

  it("rejects an unknown preset and lists the known ones", () => {
    const dir = makeDesigns({ base, other: base });
    expect(() => resolveExtends({ extends: "nope" }, dir, parse)).toThrow(
      /built-in preset \(base, other\); got: "nope"/,
    );
  });

  it.each(["../base", "base/DESIGN.md", 3, true])(
    "rejects a non-name extends %j",
    (val) => {
      const dir = makeDesigns({ base });
      expect(() => resolveExtends({ extends: val }, dir, parse)).toThrow(
        /"extends" must name a built-in preset/,
      );
    },
  );

  it("resolves a preset that extends a base preset", () => {
    const dir = makeDesigns({
      base,
      child: {
        md: "---\nextends: base\ncolors:\n  chromaScale: 0.9\n---",
        css: ".child {}",
      },
    });
    const res = resolveExtends({ extends: "child", a: 1 }, dir, parse);
    expect(res.tokens).toEqual({ a: 1 });
    // The child's tokens win over the base's; the base fills the rest.
    expect(res.parent).toEqual({
      colors: { primary: { docyardHue: 10 }, chromaScale: 0.9 },
    });
    // The base stylesheet loads first so the child can override it.
    expect(res.parentExtraCss).toBe(".base {}\n.child {}");
  });

  it("rejects a chain deeper than preset and base", () => {
    const dir = makeDesigns({
      base,
      child: { md: "---\nextends: base\n---" },
      grandchild: { md: "---\nextends: child\n---" },
    });
    expect(() => resolveExtends({ extends: "grandchild" }, dir, parse)).toThrow(
      /a base preset cannot extend another preset/,
    );
  });

  it("rejects a preset that extends itself", () => {
    const dir = makeDesigns({ loop: { md: "---\nextends: loop\n---" } });
    expect(() => resolveExtends({ extends: "loop" }, dir, parse)).toThrow(
      /cannot extend itself/,
    );
  });

  it("resolves against the shipped presets", () => {
    const dir = join(import.meta.dirname, "../../designs");
    const res = resolveExtends({ extends: "buoy" }, dir, parse);
    expect(res.parent).toHaveProperty("colors.chromaScale", 0.15);
    expect(res.parentExtraCss).toContain("Buoy");
    // The shared base rules come with it, ahead of the preset's own.
    expect(res.parentExtraCss).toContain("--dy-leading");
    expect(res.parentExtraCss!.indexOf("--dy-leading: 1.45")).toBeLessThan(
      res.parentExtraCss!.indexOf("Buoy"),
    );
  });
});

describe("resolveSiblingExtraCss", () => {
  const tmpDirs: string[] = [];
  afterEach(() => {
    for (const dir of tmpDirs.splice(0))
      rmSync(dir, { recursive: true, force: true });
  });
  const makeTmpDir = () => {
    const dir = mkdtempSync(join(tmpdir(), "docyard-design-md-test-"));
    tmpDirs.push(dir);
    return dir;
  };

  it("reads extra.css when it sits next to DESIGN.md", () => {
    const dir = makeTmpDir();
    const designMdPath = join(dir, "DESIGN.md");
    writeFileSync(designMdPath, "---\ncolors: {}\n---\n");
    writeFileSync(join(dir, "extra.css"), "body { color: red; }");

    expect(resolveSiblingExtraCss(designMdPath)).toBe("body { color: red; }");
  });

  it("returns null when no sibling extra.css exists", () => {
    const dir = makeTmpDir();
    const designMdPath = join(dir, "DESIGN.md");
    writeFileSync(designMdPath, "---\ncolors: {}\n---\n");

    expect(resolveSiblingExtraCss(designMdPath)).toBeNull();
  });

  it("only matches extra.css in the same directory, not a parent or sibling directory", () => {
    const dir = makeTmpDir();
    const nested = join(dir, "nested");
    writeFileSync(join(dir, "extra.css"), "/* wrong file */");
    mkdirSync(nested);
    const designMdPath = join(nested, "DESIGN.md");
    writeFileSync(designMdPath, "---\ncolors: {}\n---\n");

    // designMdPath's own directory (nested/) has no extra.css of its own,
    // even though the parent directory does -- dirname() must not walk up.
    expect(resolveSiblingExtraCss(designMdPath)).toBeNull();
  });

  it("resolves correctly for any DESIGN.md source (preset, auto-discovered, or path override) since all three funnel through the same path variable", () => {
    // Simulates a built-in preset's own directory shape: designs/<name>/{DESIGN.md,extra.css}
    const presetsRoot = makeTmpDir();
    const presetDir = join(presetsRoot, "tactile");
    mkdirSync(presetDir);
    const designMdPath = join(presetDir, "DESIGN.md");
    writeFileSync(designMdPath, "---\ncolors: {}\n---\n");
    writeFileSync(
      join(presetDir, "extra.css"),
      ":root { --chroma-scale: 0.15; }",
    );

    expect(resolveSiblingExtraCss(designMdPath)).toBe(
      ":root { --chroma-scale: 0.15; }",
    );
  });
});

describe("readSiteCss", () => {
  const tmpDirs: string[] = [];
  afterEach(() => {
    for (const dir of tmpDirs.splice(0))
      rmSync(dir, { recursive: true, force: true });
  });
  const sheets = (files: Record<string, string>): string[] => {
    const dir = mkdtempSync(join(tmpdir(), "docyard-sitecss-test-"));
    tmpDirs.push(dir);
    return Object.entries(files).map(([name, css]) => {
      const path = join(dir, name);
      writeFileSync(path, css);
      return path;
    });
  };

  it("has nothing when no stylesheet is listed", () => {
    expect(readSiteCss(undefined)).toEqual({ css: null, files: [] });
    expect(readSiteCss("")).toEqual({ css: null, files: [] });
  });

  it("joins the stylesheets in the listed order", () => {
    const files = sheets({ "a.css": ".a{}", "b.css": ".b{}" });
    const res = readSiteCss(JSON.stringify([files[1], files[0]]));
    expect(res.css).toBe(".b{}\n.a{}");
    expect(res.files).toEqual([files[1], files[0]]);
  });

  it("names a listed file that does not exist", () => {
    expect(() => readSiteCss('["/nowhere/site.css"]')).toThrow(
      "/nowhere/site.css",
    );
  });

  it.each(["{", "{}", "[1]"])("rejects %s", (json) => {
    expect(() => readSiteCss(json)).toThrow("DOCYARD_SITE_CSS");
  });
});
