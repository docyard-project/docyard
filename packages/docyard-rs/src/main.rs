//! The `docyard` command, as installed by `cargo install docyard`.

use std::os::unix::ffi::OsStringExt;
use std::process::ExitCode;

fn main() -> ExitCode {
    let args = std::env::args_os().skip(1).map(OsStringExt::into_vec);
    ExitCode::from(u8::try_from(docyard::run(args)).unwrap_or(1))
}
