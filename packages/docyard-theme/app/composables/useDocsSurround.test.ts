import { describe, expect, it, vi } from "vitest";
import { computed, ref, type Ref } from "vue";
import { useDocsSurround } from "./useDocsSurround";

// No page here belongs to a generated API.
vi.mock("../utils/apiFile", () => ({ apiMountOfPath: () => undefined }));

// The composables Nuxt imports by name: no sidebar sections and no API.
vi.stubGlobal("computed", computed);
vi.stubGlobal("useSidebarSections", (tree: Ref<unknown[]>) =>
  computed(() => [{ label: undefined, items: tree.value }]),
);
vi.stubGlobal("useApiManifest", () => ({ manifest: { apis: [] } }));

// The generated license page sorts by name between the project's own pages.
const navigation = ref([
  { title: "Configuration", path: "/configuration" },
  {
    title: "Legal",
    path: "/legal",
    children: [{ title: "License", path: "/legal/license" }],
  },
  { title: "Server", path: "/server" },
]);

const around = (path: string) =>
  useDocsSurround(navigation, ref(path)).value.map((l) => l?.path ?? null);

describe("useDocsSurround", () => {
  it("links the pages on either side", () => {
    expect(around("/server")[1]).toBeNull();
    expect(around("/configuration")[0]).toBeNull();
  });

  it("skips the legal pages, which only the footer links", () => {
    expect(around("/configuration")).toEqual([null, "/server"]);
    expect(around("/server")).toEqual(["/configuration", null]);
  });

  it("gives a legal page no neighbors", () => {
    expect(around("/legal/license")).toEqual([null, null]);
  });
});
