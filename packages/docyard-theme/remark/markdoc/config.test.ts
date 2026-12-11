// packages/docyard-theme/remark/markdoc/config.test.ts
import { describe, it, expect } from "vitest";
import { mergeMarkdocConfig } from "./config";

describe("mergeMarkdocConfig", () => {
  it("returns Docyard defaults when user config is empty", () => {
    const cfg = mergeMarkdocConfig({});
    expect(cfg.tags?.callout?.render).toBe("DocyardCallout");
    expect(cfg.tags?.figure?.render).toBe("DocyardFigure");
  });

  it("user tag overrides a built-in tag of the same name", () => {
    const cfg = mergeMarkdocConfig({
      tags: { callout: { render: "MyCallout" } },
    });
    expect(cfg.tags?.callout?.render).toBe("MyCallout");
  });

  it("user tag with a new name is added alongside built-ins", () => {
    const cfg = mergeMarkdocConfig({
      tags: { badge: { render: "Badge" } },
    });
    expect(cfg.tags?.badge?.render).toBe("Badge");
    expect(cfg.tags?.callout?.render).toBe("DocyardCallout");
  });

  it("user functions merge with no collision", () => {
    const fn = { parameters: {}, transform: () => "" };
    const cfg = mergeMarkdocConfig({ functions: { myFn: fn } });
    expect(cfg.functions?.myFn).toBe(fn);
  });

  it("user site-wide variables are included", () => {
    const cfg = mergeMarkdocConfig({ variables: { $site: "name" } });
    expect(cfg.variables?.$site).toBe("name");
  });

  it("user nodes override default nodes", () => {
    const nodeSchema = { render: "CustomHeading" };
    const cfg = mergeMarkdocConfig({ nodes: { heading: nodeSchema } });
    expect(cfg.nodes?.heading?.render).toBe("CustomHeading");
  });
});
