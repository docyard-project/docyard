import { describe, expect, it, vi } from "vitest";
import { createApiFileCache } from "./apiFileCache";

function setup(dev: boolean, max = 32) {
  const files = new Map<string, string>();
  const read = vi.fn(async (path: string) => {
    await Promise.resolve();
    const text = files.get(path);
    if (text === undefined) throw new Error(`no ${path}`);
    return text;
  });
  const parse = vi.fn((text: string) => {
    if (text === "bad") throw new Error("not JSON");
    return { text };
  });
  const cache = createApiFileCache({ dev, max, parse });
  const load = (path: string) => cache.load(path, read);
  return { files, read, parse, cache, load };
}

describe("createApiFileCache", () => {
  it("reads and parses a file once for concurrent loads", async () => {
    const { files, read, parse, load } = setup(false);
    files.set("/a", "A");
    const [x, y, z] = await Promise.all([load("/a"), load("/a"), load("/a")]);
    expect(x).toEqual({ text: "A" });
    expect(y).toBe(x);
    expect(z).toBe(x);
    expect(read).toHaveBeenCalledTimes(1);
    expect(parse).toHaveBeenCalledTimes(1);
  });

  it("reads again for a load whose shared read failed, such as a canceled request's", async () => {
    const { files, cache } = setup(false);
    files.set("/a", "A");
    const canceled = vi.fn(async () => {
      await Promise.resolve();
      throw new Error("aborted");
    });
    const own = vi.fn(async (path: string) => files.get(path)!);
    const [first, second] = await Promise.all([
      cache.load("/a", canceled),
      cache.load("/a", own),
    ]);
    expect(first).toBeNull();
    expect(second).toEqual({ text: "A" });
    expect(own).toHaveBeenCalledTimes(1);
  });

  it("does not read a file again outside development, and keeps no text", async () => {
    const { files, read, cache, load } = setup(false);
    files.set("/a", "A");
    await load("/a");
    files.set("/a", "changed");
    expect(await load("/a")).toEqual({ text: "A" });
    expect(read).toHaveBeenCalledTimes(1);
    expect(cache.storedText("/a")).toBeUndefined();
  });

  it("in development, reads again and parses only a changed file", async () => {
    const { files, read, parse, cache, load } = setup(true);
    files.set("/a", "A");
    const first = await load("/a");
    expect(cache.storedText("/a")).toBe("A");
    expect(await load("/a")).toBe(first);
    expect(read).toHaveBeenCalledTimes(2);
    expect(parse).toHaveBeenCalledTimes(1);
    files.set("/a", "B");
    expect(await load("/a")).toEqual({ text: "B" });
    expect(parse).toHaveBeenCalledTimes(2);
  });

  it("keeps the most recently used files", async () => {
    const { files, read, cache, load } = setup(false, 2);
    for (const p of ["/a", "/b", "/c"]) files.set(p, p);
    await load("/a");
    await load("/b");
    await load("/a"); // /b is now the least recently used
    await load("/c");
    expect(cache.size).toBe(2);
    read.mockClear();
    await load("/a");
    await load("/c");
    expect(read).not.toHaveBeenCalled();
    await load("/b");
    expect(read).toHaveBeenCalledTimes(1);
  });

  it("returns null for a file it cannot read, and does not keep that", async () => {
    const { files, read, cache, load } = setup(false);
    expect(await load("/a")).toBeNull();
    expect(cache.size).toBe(0);
    files.set("/a", "A");
    expect(await load("/a")).toEqual({ text: "A" });
    expect(read).toHaveBeenCalledTimes(2);
  });

  it("passes on a parse error, and reads the file again next time", async () => {
    const { files, read, load } = setup(false);
    files.set("/a", "bad");
    await expect(load("/a")).rejects.toThrow("not JSON");
    files.set("/a", "A");
    expect(await load("/a")).toEqual({ text: "A" });
    expect(read).toHaveBeenCalledTimes(2);
  });
});
