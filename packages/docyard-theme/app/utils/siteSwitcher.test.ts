import { describe, expect, it } from "vitest";
import { switcherItems } from "./siteSwitcher";

const home = { label: "DeformOps", to: "/" };

describe("switcherItems", () => {
  it("passes each site's icon and description to its entry", () => {
    const items = switcherItems(
      [
        { label: "P8N", to: "https://example.org/" },
        {
          label: "DeformOps",
          to: "https://example.org/deformops/",
          description: "Deformable registration",
          icon: "i-lucide-braces",
        },
      ],
      "/deformops/",
      home,
    );
    expect(items[1]).toMatchObject({
      label: "DeformOps",
      description: "Deformable registration",
      icon: "i-lucide-braces",
    });
    expect(items[0]?.icon).toBeUndefined();
  });

  it("marks the entry at this site's base path as the current one", () => {
    const items = switcherItems(
      [
        { label: "P8N", to: "https://example.org/" },
        { label: "DeformOps", to: "https://example.org/deformops" },
      ],
      "/deformops",
      home,
    );
    expect(items.map((item) => item.current)).toEqual([false, true]);
    expect(items[1]?.["aria-current"]).toBe("true");
    expect(items[0]?.["aria-current"]).toBeUndefined();
  });

  // The base path is the decoded path of site.url without repeated slashes
  // at its ends; the menu holds each address as the root's file writes it.
  it("marks the current entry whatever form its address is written in", () => {
    const cases: [string, string][] = [
      ["https://example.org//deformops", "/deformops/"],
      ["https://example.org/deformops//", "/deformops/"],
      ["https://example.org/a//b/", "/a/b/"],
      ["https://example.org/%7Euser", "/~user/"],
      ["https://example.org/~user/", "/%7Euser/"],
      ["https://example.org/my%20site/", "/my site/"],
      ["https://example.org/a/./b/../c", "/a/c/"],
    ];
    for (const [to, base] of cases) {
      const items = switcherItems(
        [
          { label: "P8N", to: "https://example.org/" },
          { label: "Here", to },
        ],
        base,
        home,
      );
      expect(
        items.map((item) => item.current),
        `${to} at ${base}`,
      ).toEqual([false, true]);
    }
  });

  // An escaped slash belongs to its segment; it is no separator.
  it("keeps an escaped slash inside its segment", () => {
    const entries = [
      { label: "P8N", to: "https://example.org/" },
      { label: "Here", to: "https://example.org/a%2Fb/" },
    ];
    expect(
      switcherItems(entries, "/a/b/", home).map((item) => item.current),
    ).toEqual([true, false, false]);
    expect(
      switcherItems(entries, "/a%2Fb/", home).map((item) => item.current),
    ).toEqual([false, true]);
  });

  it("keeps an address it cannot decode apart from others", () => {
    const items = switcherItems(
      [{ label: "Odd", to: "https://example.org/%E0%A4%A/" }],
      "/other/",
      home,
    );
    expect(items.map((item) => item.current)).toEqual([true, false]);
  });

  it("adds this site first, linking home, when the list misses it", () => {
    const items = switcherItems(
      [{ label: "P8N", to: "https://example.org/" }],
      "/other/",
      home,
    );
    expect(items[0]).toMatchObject({
      label: "DeformOps",
      to: "/",
      current: true,
    });
    expect(items).toHaveLength(2);
  });
});
