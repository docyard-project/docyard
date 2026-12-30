// The languages of fenced code blocks that are colored, by every name a fence
// can call them. A fence whose language is absent here renders as plain,
// uncolored text. Each entry must be a real `@shikijs/langs/<name>` module; an
// unknown name fails the build. `cuda`, `cu`, and `c++` have none, so they are
// aliased to `cpp` at parse time (see remark/fences.ts).
//
// The highlighter loads a language at the first fence that names an entry of
// this list. It knows the other names of a language only once that is loaded,
// so a name missing here is colored or not depending on which pages came
// before; each language is listed with all of its names.
export const highlightLangs = [
  // Systems / ML: the primary audience documents these
  "python",
  "py",
  "cpp",
  "c",
  "rust",
  "rs",
  "go",
  // Shell / ops
  "shellscript",
  "bash",
  "sh",
  "shell",
  "zsh",
  "powershell",
  "ps",
  "ps1",
  "docker",
  "dockerfile",
  "make",
  "makefile",
  // Config / data
  "toml",
  "yaml",
  "yml",
  "json",
  "jsonc",
  "json5",
  "ini",
  "properties",
  "sql",
  "diff",
  "nix",
  // Web / authoring
  "typescript",
  "ts",
  "cts",
  "mts",
  "tsx",
  "jsx",
  "javascript",
  "js",
  "cjs",
  "mjs",
  "http",
  "vue",
  "html",
  "css",
  "markdown",
  "md",
  "r",
] as const;
