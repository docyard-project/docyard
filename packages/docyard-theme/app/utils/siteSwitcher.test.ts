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
