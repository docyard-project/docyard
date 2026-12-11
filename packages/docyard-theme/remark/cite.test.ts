import { describe, it, expect } from "vitest";
import remarkCite, { tokenizeCitations } from "./cite";

type MdNode = {
  type: string;
  value?: string;
  data?: unknown;
  children?: MdNode[];
};

function runPlugin(tree: MdNode): MdNode {
  (remarkCite() as (t: MdNode) => void)(tree);
  return tree;
}

describe("tokenizeCitations", () => {
  it("returns a single text segment when there are no citations", () => {
    expect(tokenizeCitations("plain prose")).toEqual([
      { kind: "text", value: "plain prose" },
    ]);
  });
  it("extracts a bare @key with surrounding text", () => {
    expect(tokenizeCitations("see @smith2023 now")).toEqual([
      { kind: "text", value: "see " },
      { kind: "cite", keys: ["smith2023"] },
      { kind: "text", value: " now" },
    ]);
  });
  it("does not treat trailing punctuation as part of the key", () => {
    expect(tokenizeCitations("ok @smith2023.")).toEqual([
      { kind: "text", value: "ok " },
      { kind: "cite", keys: ["smith2023"] },
      { kind: "text", value: "." },
    ]);
  });
  it("supports hyphenated and underscored keys", () => {
    expect(tokenizeCitations("@van-der-waals2020 and @smith_2023")).toEqual([
      { kind: "cite", keys: ["van-der-waals2020"] },
      { kind: "text", value: " and " },
      { kind: "cite", keys: ["smith_2023"] },
    ]);
  });
  it("does NOT match an email address", () => {
    expect(tokenizeCitations("mail me at user@example.com please")).toEqual([
      { kind: "text", value: "mail me at user@example.com please" },
    ]);
  });
  it("groups bracketed citations into one segment", () => {
    expect(tokenizeCitations("results [@a2020; @b2021] hold")).toEqual([
      { kind: "text", value: "results " },
      { kind: "cite", keys: ["a2020", "b2021"] },
      { kind: "text", value: " hold" },
    ]);
  });
  it("handles a single bracketed key", () => {
    expect(tokenizeCitations("[@only2024]")).toEqual([
      { kind: "cite", keys: ["only2024"] },
    ]);
  });
  it("treats two adjacent bare keys as two segments", () => {
    expect(tokenizeCitations("@a2020 @b2021")).toEqual([
      { kind: "cite", keys: ["a2020"] },
      { kind: "text", value: " " },
      { kind: "cite", keys: ["b2021"] },
    ]);
  });
});

describe("remarkCite plugin", () => {
  it("replaces a @key text node with text + cite nodes", () => {
    const tree: MdNode = {
      type: "root",
      children: [
        {
          type: "paragraph",
          children: [{ type: "text", value: "see @smith2023 now" }],
        },
      ],
    };
    runPlugin(tree);
    const para = tree.children![0]!;
    expect(para.children!.map((c) => c.type)).toEqual(["text", "cite", "text"]);
    expect(para.children![1]!.data).toEqual({
      hName: "docyard-cite",
      hProperties: { bib: "smith2023" },
    });
    expect(para.children![0]!).toEqual({ type: "text", value: "see " });
    expect(para.children![2]!).toEqual({ type: "text", value: " now" });
  });
  it("joins grouped keys into one cite with space-separated bib", () => {
    const tree: MdNode = {
      type: "root",
      children: [
        { type: "paragraph", children: [{ type: "text", value: "[@a; @b]" }] },
      ],
    };
    runPlugin(tree);
    expect(tree.children![0]!.children![0]!.data).toEqual({
      hName: "docyard-cite",
      hProperties: { bib: "a b" },
    });
  });
  it("leaves inlineCode nodes untouched", () => {
    const tree: MdNode = {
      type: "root",
      children: [
        {
          type: "paragraph",
          children: [{ type: "inlineCode", value: "@notacite" }],
        },
      ],
    };
    runPlugin(tree);
    expect(tree.children![0]!.children![0]!).toEqual({
      type: "inlineCode",
      value: "@notacite",
    });
  });
});

describe("tokenizeCitations crossref exclusion", () => {
  it("leaves a bare @fig- reference as literal text", () => {
    expect(tokenizeCitations("see @fig-arch now")).toEqual([
      { kind: "text", value: "see @fig-arch now" },
    ]);
  });

  it("leaves @tbl-, @eq-, @sec-, @lst- references as text", () => {
    for (const ref of ["@tbl-data", "@eq-emc", "@sec-intro", "@lst-code"]) {
      expect(tokenizeCitations(`ref ${ref} end`)).toEqual([
        { kind: "text", value: `ref ${ref} end` },
      ]);
    }
  });

  it("still cites a normal key next to a crossref", () => {
    expect(tokenizeCitations("@smith2023 and @fig-arch")).toEqual([
      { kind: "cite", keys: ["smith2023"] },
      { kind: "text", value: " and @fig-arch" },
    ]);
  });
});
