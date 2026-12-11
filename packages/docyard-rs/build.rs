//! Builds the Go extraction library as a static archive and links it in.
//!
//! Source lookup, first match wins:
//!
//! 1. `DOCYARD_STATIC_LIB_DIR`: a directory holding a prebuilt
//!    `libdocyard.a` (built with `go build -buildmode=c-archive
//!    ./cmd/docyard-lib`). Nothing is compiled.
//! 2. `go/` inside this crate: the Go module with its dependencies included,
//!    as published to crates.io. Builds offline.
//! 3. `../docyard`: the Go module in a checkout of the Docyard repository.
//!
//! Options 2 and 3 need Go 1.22 or newer and a C compiler. On docs.rs (which
//! has neither) the build is skipped, since rustdoc does not link.

use std::env;
use std::io::ErrorKind;
use std::path::{Path, PathBuf};
use std::process::Command;

fn main() {
    println!("cargo:rerun-if-env-changed=DOCYARD_STATIC_LIB_DIR");
    println!("cargo:rerun-if-env-changed=GO");
    println!("cargo:rerun-if-env-changed=DOCS_RS");
    if env::var_os("DOCS_RS").is_some() {
        return;
    }

    let target_os = env::var("CARGO_CFG_TARGET_OS").unwrap();
    let target_arch = env::var("CARGO_CFG_TARGET_ARCH").unwrap();

    let lib_dir = match env::var_os("DOCYARD_STATIC_LIB_DIR") {
        Some(dir) => PathBuf::from(dir),
        None => build_go(&target_os, &target_arch),
    };

    println!("cargo:rustc-link-search=native={}", lib_dir.display());
    println!("cargo:rustc-link-lib=static=docyard");
    match target_os.as_str() {
        "linux" => println!("cargo:rustc-link-lib=pthread"),
        "macos" => {
            println!("cargo:rustc-link-lib=framework=CoreFoundation");
            println!("cargo:rustc-link-lib=framework=Security");
        }
        _ => {}
    }
}

fn build_go(target_os: &str, target_arch: &str) -> PathBuf {
    let goos = match target_os {
        "linux" => "linux",
        "macos" => "darwin",
        other => panic!(
            "docyard: building the Go library for target OS {other:?} is not supported; \
             build libdocyard.a yourself and set DOCYARD_STATIC_LIB_DIR"
        ),
    };
    let goarch = match target_arch {
        "x86_64" => "amd64",
        "aarch64" => "arm64",
        other => panic!(
            "docyard: building the Go library for target architecture {other:?} is not \
             supported; build libdocyard.a yourself and set DOCYARD_STATIC_LIB_DIR"
        ),
    };

    let manifest_dir = PathBuf::from(env::var("CARGO_MANIFEST_DIR").unwrap());
    let packaged = manifest_dir.join("go");
    let (src, offline) = if packaged.join("go.mod").exists() {
        (packaged, true)
    } else {
        let checkout = manifest_dir.join("../docyard");
        if !checkout.join("go.mod").exists() {
            panic!(
                "docyard: Go sources not found in {} or {}",
                manifest_dir.join("go").display(),
                checkout.display()
            );
        }
        if !checkout.join("internal/site/assets.tar.gz").exists() {
            panic!(
                "docyard: the embedded site files are not packed; run \
                 `go generate ./internal/site` in {}",
                checkout.display()
            );
        }
        (checkout, false)
    };
    rerun_if_changed(&src);

    let out_dir = PathBuf::from(env::var("OUT_DIR").unwrap());
    let go = env::var("GO").unwrap_or_else(|_| "go".to_string());
    let mut cmd = Command::new(&go);
    cmd.current_dir(&src)
        .arg("build")
        .arg("-buildmode=c-archive")
        .arg("-trimpath")
        .arg(format!(
            "-ldflags=-X github.com/docyard-project/docyard/packages/docyard/internal/version.Version={}",
            env::var("CARGO_PKG_VERSION").unwrap()
        ));
    if offline {
        cmd.arg("-mod=vendor");
    }
    cmd.arg("-o")
        .arg(out_dir.join("libdocyard.a"))
        .arg("./cmd/docyard-lib")
        .env("CGO_ENABLED", "1")
        .env("GOOS", goos)
        .env("GOARCH", goarch);
    // Sandboxed builds (Nix, some CI) have no writable home directory, which
    // is where Go keeps its build cache by default.
    if env::var_os("GOCACHE").is_none() {
        cmd.env("GOCACHE", out_dir.join("go-cache"));
    }

    let status = match cmd.status() {
        Ok(status) => status,
        Err(err) if err.kind() == ErrorKind::NotFound => panic!(
            "docyard: `{go}` was not found. Building this crate needs Go 1.22 or newer \
             and a C compiler; install Go, set GO to its path, or set \
             DOCYARD_STATIC_LIB_DIR to a directory with a prebuilt libdocyard.a"
        ),
        Err(err) => panic!("docyard: could not run `{go}`: {err}"),
    };
    if !status.success() {
        panic!("docyard: `go build -buildmode=c-archive` failed with {status}");
    }
    out_dir
}

fn rerun_if_changed(dir: &Path) {
    for name in ["go.mod", "go.sum", "cmd/docyard-lib", "internal"] {
        println!("cargo:rerun-if-changed={}", dir.join(name).display());
    }
}
