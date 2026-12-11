//! Rust bindings for [Docyard](https://docyard-project.github.io)'s API
//! extractor.
//!
//! Docyard reads Python packages, Rust crates, TypeScript modules, and
//! OpenAPI specs and describes their public API in one JSON schema. This
//! crate runs that extraction in process: the extraction engine is a Go
//! library, compiled and linked statically when the crate is built.
//!
//! ```no_run
//! let files = docyard::extract("docyard.toml")?;
//! for file in &files {
//!     println!("{} ({}): {} items", file.name, file.language, file.items.len());
//! }
//! # Ok::<(), docyard::Error>(())
//! ```
//!
//! The configuration file lists the APIs to extract; paths in it are
//! relative to the file. Extraction still runs each language's own tools:
//! Python for Python packages, the TypeScript compiler (through Node) for
//! TypeScript, and `cargo` with a nightly toolchain for Rust crates. OpenAPI
//! specs need nothing else.
//!
//! # Building
//!
//! Building the crate needs Go 1.22 or newer and a C compiler, on Linux or
//! macOS (x86-64 or ARM64). To link a prebuilt `libdocyard.a` instead, set
//! `DOCYARD_STATIC_LIB_DIR` to the directory that holds it.

#![warn(missing_docs)]

use std::ffi::{c_char, c_int, CStr, CString};
use std::fmt;
use std::path::Path;

#[allow(missing_docs)]
pub mod schema;

pub use schema::{
    Base, Content, Decorator, Deprecation, Diagnostic, Example, File, Generator, Http, Item,
    OAuthFlow, Overload, Param, Raise, Ref, Repository, Request, Response, Returns, Scope, Section,
    SecurityRequirement, SecurityScheme, SecurityUse, Server, Source, TypeParam, SCHEMA_VERSION,
};

extern "C" {
    fn docyard_extract(config_path: *const c_char) -> *mut c_char;
    fn docyard_free(ptr: *mut c_char);
    fn docyard_run(argc: c_int, argv: *const *const c_char) -> c_int;
}

/// Why an extraction failed.
#[derive(Debug)]
#[non_exhaustive]
pub enum Error {
    /// The configuration path is not valid UTF-8 or contains a NUL byte.
    InvalidPath,
    /// The extractor reported an error, such as a missing configuration file
    /// or a failing language backend.
    Extraction(String),
    /// The extractor returned output that is not the expected JSON.
    Json(serde_json::Error),
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::InvalidPath => {
                f.write_str("configuration path is not valid UTF-8 or contains a NUL byte")
            }
            Error::Extraction(msg) => write!(f, "extraction failed: {msg}"),
            Error::Json(err) => write!(f, "unexpected extractor output: {err}"),
        }
    }
}

impl std::error::Error for Error {
    fn source(&self) -> Option<&(dyn std::error::Error + 'static)> {
        match self {
            Error::Json(err) => Some(err),
            _ => None,
        }
    }
}

/// Extracts every API listed in a Docyard configuration file
/// (`docyard.toml`).
///
/// Returns one [`File`] per configured API, in configuration order. Nothing
/// is written to disk.
pub fn extract(config_path: impl AsRef<Path>) -> Result<Vec<File>, Error> {
    let raw = extract_json(config_path)?;
    serde_json::from_str(&raw).map_err(Error::Json)
}

/// Like [`extract`], but returns the extractor's JSON output unparsed: an
/// array of `.docs.json` documents.
pub fn extract_json(config_path: impl AsRef<Path>) -> Result<String, Error> {
    let path = config_path.as_ref().to_str().ok_or(Error::InvalidPath)?;
    let c_path = CString::new(path).map_err(|_| Error::InvalidPath)?;

    // SAFETY: docyard_extract takes a NUL-terminated string, which it only
    // reads, and returns a NUL-terminated string allocated with malloc that
    // the caller owns. It is copied here and then released with docyard_free
    // exactly once.
    let raw = unsafe {
        let ptr = docyard_extract(c_path.as_ptr());
        if ptr.is_null() {
            return Err(Error::Extraction("the extractor returned no output".into()));
        }
        let text = CStr::from_ptr(ptr).to_string_lossy().into_owned();
        docyard_free(ptr);
        text
    };

    if raw.trim_start().starts_with('{') {
        #[derive(serde::Deserialize)]
        struct Failure {
            error: String,
        }
        if let Ok(failure) = serde_json::from_str::<Failure>(&raw) {
            return Err(Error::Extraction(failure.error));
        }
    }
    Ok(raw)
}

/// Runs the `docyard` command line with these arguments (without a program
/// name) and returns its exit status.
///
/// The commands run in this process and write to its standard output and
/// error streams; `docyard::run(["--help"])` lists them. An argument that
/// contains a NUL byte is refused with status 2.
pub fn run<I, S>(args: I) -> i32
where
    I: IntoIterator<Item = S>,
    S: Into<Vec<u8>>,
{
    let Ok(args) = args
        .into_iter()
        .map(CString::new)
        .collect::<Result<Vec<_>, _>>()
    else {
        eprintln!("docyard: an argument contains a NUL byte");
        return 2;
    };
    let pointers: Vec<*const c_char> = args.iter().map(|arg| arg.as_ptr()).collect();
    // SAFETY: pointers holds argc NUL-terminated strings that outlive the
    // call, and docyard_run only reads them.
    unsafe { docyard_run(pointers.len() as c_int, pointers.as_ptr()) }
}
