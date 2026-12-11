import { describe, expect, it } from "vitest";
import {
  adoptSelfChildIcon,
  adoptSharedChildIcon,
  withDefaultNavIcon,
  type NavIconItem,
} from "./navIcon";

describe("withDefaultNavIcon", () => {
  it("fills in the default icon when an item has none", () => {
    const result = withDefaultNavIcon(
      [
        { title: "Getting Started", path: "/docs/getting-started" },
      ] as NavIconItem[],
      "i-lucide-file",
    );
    expect(result[0]!.icon).toBe("i-lucide-file");
  });

  it("keeps an item's own icon instead of overriding it", () => {
    const result = withDefaultNavIcon(
      [
        { title: "Quick Start", path: "/docs", icon: "i-lucide-rocket" },
      ] as NavIconItem[],
      "i-lucide-file",
    );
    expect(result[0]!.icon).toBe("i-lucide-rocket");
  });

  it("applies the fallback recursively to children", () => {
    const result = withDefaultNavIcon(
      [
        {
          title: "Authoring",
          path: "/docs/authoring",
          children: [
            { title: "Quarto", path: "/docs/authoring/quarto" },
            {
              title: "Citations",
              path: "/docs/authoring/citations",
              icon: "i-lucide-quote",
            },
          ],
        },
      ] as NavIconItem[],
      "i-lucide-file",
    );
    expect(result[0]!.icon).toBe("i-lucide-file");
    expect(result[0]!.children![0]!.icon).toBe("i-lucide-file");
    expect(result[0]!.children![1]!.icon).toBe("i-lucide-quote");
  });

  it("does not mutate the input items", () => {
    const input = [{ title: "Docs", path: "/docs" }] as NavIconItem[];
    withDefaultNavIcon(input, "i-lucide-file");
    expect(input[0]!.icon).toBeUndefined();
  });
});

describe("adoptSelfChildIcon", () => {
  it("adopts the self-child's icon when the section has none of its own", () => {
    // A top-level directory's own index page becomes a same-path child
    // ("Documentation") instead of merging onto the synthetic section
    // wrapper ("Docs") the way a nested directory's index page would.
    const result = adoptSelfChildIcon([
      {
        title: "Docs",
        path: "/docs",
        page: false,
        children: [
          {
            title: "Documentation",
            path: "/docs",
            icon: "i-lucide-book-open",
          },
          { title: "Getting Started", path: "/docs/getting-started" },
        ],
      },
    ] as NavIconItem[]);
    expect(result[0]!.icon).toBe("i-lucide-book-open");
  });

  it("keeps a section's own icon instead of overriding it", () => {
    const result = adoptSelfChildIcon([
      {
        title: "Authoring",
        path: "/docs/authoring",
        icon: "i-lucide-pencil-line",
        page: false,
        children: [
          { title: "Overview", path: "/docs/authoring", icon: "i-lucide-file" },
        ],
      },
    ] as NavIconItem[]);
    expect(result[0]!.icon).toBe("i-lucide-pencil-line");
  });

  it("leaves a section with no self-child icon to adopt untouched", () => {
    const result = adoptSelfChildIcon([
      {
        title: "Docs",
        path: "/docs",
        page: false,
        children: [{ title: "Getting Started", path: "/docs/getting-started" }],
      },
    ] as NavIconItem[]);
    expect(result[0]!.icon).toBeUndefined();
  });

  it("recurses into nested sections", () => {
    const result = adoptSelfChildIcon([
      {
        title: "Docs",
        path: "/docs",
        page: false,
        children: [
          {
            title: "Authoring",
            path: "/docs/authoring",
            page: false,
            children: [
              {
                title: "Overview",
                path: "/docs/authoring",
                icon: "i-lucide-pencil-line",
              },
            ],
          },
        ],
      },
    ] as NavIconItem[]);
    expect(result[0]!.children![0]!.icon).toBe("i-lucide-pencil-line");
  });
});

describe("adoptSharedChildIcon", () => {
  it("gives a page-less group the icon all of its children share", () => {
    const [group] = adoptSharedChildIcon([
      {
        title: "Legal",
        path: "/legal",
        page: false,
        children: [
          { title: "Privacy", path: "/legal/privacy", icon: "i-lucide-scale" },
          { title: "Terms", path: "/legal/terms", icon: "i-lucide-scale" },
        ],
      },
    ] as NavIconItem[]);
    expect(group!.icon).toBe("i-lucide-scale");
  });

  it("leaves the group alone when children disagree or lack an icon", () => {
    const result = adoptSharedChildIcon([
      {
        title: "Mixed",
        path: "/mixed",
        page: false,
        children: [
          { title: "A", path: "/mixed/a", icon: "i-lucide-scale" },
          { title: "B", path: "/mixed/b", icon: "i-lucide-rocket" },
        ],
      },
      {
        title: "Partial",
        path: "/partial",
        page: false,
        children: [
          { title: "A", path: "/partial/a", icon: "i-lucide-scale" },
          { title: "B", path: "/partial/b" },
        ],
      },
    ] as NavIconItem[]);
    expect(result[0]!.icon).toBeUndefined();
    expect(result[1]!.icon).toBeUndefined();
  });

  it("keeps a group's own icon and ignores nodes that are pages", () => {
    const result = adoptSharedChildIcon([
      {
        title: "Own",
        path: "/own",
        page: false,
        icon: "i-lucide-book",
        children: [{ title: "A", path: "/own/a", icon: "i-lucide-scale" }],
      },
      {
        title: "Indexed",
        path: "/indexed",
        children: [{ title: "A", path: "/indexed/a", icon: "i-lucide-scale" }],
      },
    ] as NavIconItem[]);
    expect(result[0]!.icon).toBe("i-lucide-book");
    expect(result[1]!.icon).toBeUndefined();
  });
});
