/** Parsed files by their URL, the most recently used ones kept. */
export interface ApiFileCache<T> {
  /**
   * The parsed file at `path`, read with `read` unless it is cached; null
   * when it cannot be read. Concurrent loads of one file share a read and a
   * parse; a load whose shared read failed reads once more with its own
   * `read`, since another request's read can fail for that request alone
   * (it was canceled). A parse error is passed on and nothing is kept.
   */
  load(
    path: string,
    read: (path: string) => Promise<string>,
  ): Promise<T | null>;
  /** The number of files kept. */
  readonly size: number;
  /** The text kept with a file; only development keeps it. */
  storedText(path: string): string | undefined;
}

/**
 * A cache of parsed files that keeps the `max` most recently used ones.
 * Outside development the files do not change while the process runs, so a
 * kept file is used without reading it again, and its text is not kept. In
 * development every load reads the file and parses it again only when its
 * text changed, so a re-extraction takes effect at once.
 */
export function createApiFileCache<T>(options: {
  dev: boolean;
  max: number;
  parse: (text: string, path: string) => T;
}): ApiFileCache<T> {
  const { dev, max, parse } = options;
  const kept = new Map<string, { value: T; text?: string }>();
  const pending = new Map<string, Promise<T | null>>();

  // A Map iterates in insertion order, so the first key is the least
  // recently used.
  function keep(path: string, entry: { value: T; text?: string }) {
    kept.delete(path);
    kept.set(path, entry);
    while (kept.size > max) kept.delete(kept.keys().next().value!);
  }

  async function fetchAndParse(
    path: string,
    read: (path: string) => Promise<string>,
  ): Promise<T | null> {
    let text: string;
    try {
      text = await read(path);
    } catch {
      return null;
    }
    const cached = kept.get(path);
    if (cached && cached.text === text) {
      keep(path, cached);
      return cached.value;
    }
    const value = parse(text, path);
    keep(path, dev ? { value, text } : { value });
    return value;
  }

  return {
    load(path, read) {
      const cached = kept.get(path);
      if (cached && !dev) {
        keep(path, cached);
        return Promise.resolve(cached.value);
      }
      const start = () => {
        const loading = fetchAndParse(path, read).finally(() =>
          pending.delete(path),
        );
        pending.set(path, loading);
        return loading;
      };
      const shared = pending.get(path);
      if (!shared) return start();
      return shared.then((value) =>
        value === null ? (pending.get(path) ?? start()) : value,
      );
    },
    get size() {
      return kept.size;
    },
    storedText(path) {
      return kept.get(path)?.text;
    },
  };
}
