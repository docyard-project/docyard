import { describe, expect, it } from "vitest";
import { sidebarFilterShown } from "./sidebarFilter";

describe("sidebarFilterShown", () => {
  it("shows the filter where the sidebar lists one section", () => {
    for (const navigation of ["tabs", "header"]) {
      expect(sidebarFilterShown({ navigation, sidebarFilter: true })).toBe(
        true,
      );
    }
  });

  // The sidebar then lists the whole site, as the header search covers it.
  it("never shows it in sidebar mode, however it is configured", () => {
    expect(
      sidebarFilterShown({ navigation: "sidebar", sidebarFilter: true }),
    ).toBe(false);
    expect(sidebarFilterShown({ sidebarFilter: true })).toBe(false);
  });

  it("stays off where the site turns it off", () => {
    for (const navigation of ["sidebar", "tabs", "header"]) {
      expect(sidebarFilterShown({ navigation, sidebarFilter: false })).toBe(
        false,
      );
    }
    expect(sidebarFilterShown(undefined)).toBe(false);
  });
});
