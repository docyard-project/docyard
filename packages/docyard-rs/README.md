# docyard

[Docyard](https://docyard-project.github.io) builds documentation sites
from Markdown and from API references
extracted from Python, Rust, TypeScript, and OpenAPI sources.
This crate provides the `docyard` command
and Rust bindings for the extractor.

## The command

```sh
cargo install docyard
docyard init
docyard dev
```

Building a site also needs Node 24 or newer, with npm or Bun.

## The library

```rust
let files = docyard::extract("docyard.toml")?;
for file in &files {
    println!("{} ({}): {} items", file.name, file.language, file.items.len());
}
```

`docyard.toml` lists the APIs to extract,
with paths relative to the file:

```toml
[[api]]
language = "python"
src = "python/mypkg"

[[api]]
language = "rust"
src = "crates/my-crate"

[[api]]
language = "typescript"
src = "src/index.ts"

[[api]]
language = "openapi"
src = "api/openapi.yaml"
```

`extract` returns one `docyard::File` per API, in that order
(a versioned API gives one per version, newest release first),
and writes nothing to disk.
`extract_json` returns the same result as unparsed JSON.

## Requirements

Building the crate needs Go 1.22 or newer and a C compiler,
on Linux or macOS (x86-64 or ARM64):
the extraction engine is a Go library,
compiled and linked statically by the build script.
To link a prebuilt `libdocyard.a` instead,
set `DOCYARD_STATIC_LIB_DIR` to the directory that holds it.

At run time, each language backend uses that language's own tools:
Python for Python packages,
Node with the TypeScript compiler for TypeScript,
and `cargo` with a nightly toolchain for Rust crates.
OpenAPI specs need nothing else.

## License

Docyard is licensed under the Apache License, Version 2.0.
The published crate also contains the Go libraries the command is built with,
under their own licenses in `go/vendor`:
`github.com/BurntSushi/toml` (MIT),
`github.com/spf13/cobra` and `github.com/inconshreveable/mousetrap` (Apache-2.0),
`github.com/spf13/pflag` (BSD-3-Clause),
and `gopkg.in/yaml.v3` (MIT and Apache-2.0).
