//! A small crate that exercises the Rust extractor.
//!
//! The data types live in [`geometry`], and [`MathError`] is the error type
//! of the free functions.
//!
//! # Examples
//!
//! ```
//! use docyard_rust_fixture::prelude::*;
//! # let _hidden = 1;
//!
//! assert_eq!(add(1, 2), 3);
//! ```
//!
//! # Feature flags
//!
//! | Feature | Effect                   |
//! | ------- | ------------------------ |
//! | `extra` | Enables the extra module. |

#![warn(missing_docs)]

use std::fmt;
use std::sync::atomic::AtomicU32;

pub mod geometry;

#[cfg(feature = "extra")]
pub mod extra;

mod internal;

pub use internal::Limits;

/// The names most programs need.
pub mod prelude {
    pub use crate::add;
    pub use crate::geometry::*;
}

/// The largest value the functions accept.
pub const MAX: u32 = 10;

/// Twice [`MAX`].
pub const DOUBLE_MAX: u32 = MAX * 2;

/// The name of the crate.
pub static NAME: &str = "fixture";

/// How often something happened.
pub static COUNTER: AtomicU32 = AtomicU32::new(0);

/// A result with the error type of this crate by default.
pub type Res<T, E = MathError> = Result<T, E>;

/// Adds two numbers.
///
/// Longer description used to check summary and description splitting.
///
/// # Examples
///
/// ```
/// assert_eq!(docyard_rust_fixture::add(1, 2), 3);
/// ```
pub fn add(left: u64, right: u64) -> u64 {
    left + right
}

/// Adds two numbers.
#[deprecated(since = "0.2.0", note = "use `add` instead")]
pub fn old_add(left: u64, right: u64) -> u64 {
    add(left, right)
}

/// Divides one number by another.
///
/// # Errors
///
/// Returns [`MathError::DivideByZero`] if `divisor` is zero, and
/// [`MathError::Overflow`] if the result does not fit.
///
/// # Panics
///
/// Never panics. This section exists to check that it is split off.
///
/// # Examples
///
/// Divides evenly:
///
/// ```
/// # fn main() -> Result<(), docyard_rust_fixture::MathError> {
/// assert_eq!(docyard_rust_fixture::checked_div(6, 3)?, 2);
/// # Ok(())
/// # }
/// ```
///
/// ## Division by zero
///
/// ```should_panic
/// docyard_rust_fixture::checked_div(1, 0).unwrap();
/// ```
///
/// ```text
/// not rust
/// ```
pub fn checked_div(dividend: u32, divisor: u32) -> Res<u32> {
    if divisor == 0 {
        return Err(MathError::DivideByZero);
    }
    Ok(dividend / divisor)
}

/// Parses a number.
///
/// # Errors
///
/// Returns an [error](MathError) when the text is not a number. The
/// [`Point::new`](geometry::Point::new) constructor never fails, and is
/// mentioned only to check that it is not listed as an error.
pub fn parse(text: &str) -> Result<u32, MathError> {
    text.parse().map_err(|_| MathError::DivideByZero)
}

/// Returns the longer of two strings.
pub fn longest<'a>(a: &'a str, b: &'a str) -> &'a str {
    if a.len() >= b.len() {
        a
    } else {
        b
    }
}

/// Sums the items of an iterator.
pub fn total<I>(items: I) -> u32
where
    I: IntoIterator<Item = u32>,
{
    items.into_iter().sum()
}

/// Returns the square of a value, usable in constants.
#[must_use]
pub const fn square(x: u32) -> u32 {
    x * x
}

/// Downloads a resource.
pub async fn fetch(url: impl AsRef<str>) -> Res<String> {
    Ok(url.as_ref().to_string())
}

/// Reads a byte through a raw pointer.
///
/// # Safety
///
/// `ptr` must be valid for reads.
pub unsafe fn read(ptr: *const u8) -> u8 {
    *ptr
}

/// Adds two C integers.
pub extern "C" fn c_add(a: i32, b: i32) -> i32 {
    a + b
}

/// Applies a function twice.
pub fn twice<F>(x: u32, f: F) -> u32
where
    F: Fn(u32) -> u32,
{
    f(f(x))
}

#[doc(hidden)]
pub fn hidden() {}

fn private_helper() -> u32 {
    0
}

/// Builds a pair, or the default pair with no arguments.
///
/// # Examples
///
/// ```
/// use docyard_rust_fixture::pair;
///
/// assert_eq!(pair!(1, 2), (1, 2));
/// ```
#[macro_export]
macro_rules! pair {
    () => {
        (0, 0)
    };
    ($a:expr, $b:expr) => {
        ($a, $b)
    };
}

/// Builds the unit value.
#[macro_export]
macro_rules! unit {
    () => {
        ()
    };
}

/// The error of the free functions.
///
/// Matches need a wildcard arm.
#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum MathError {
    /// The divisor was zero.
    DivideByZero,
    /// A result was too large. Holds the operands.
    Overflow(u32, u32),
    /// An argument was out of range.
    OutOfRange {
        /// The offending value.
        value: u32,
        /// The largest accepted value.
        max: u32,
    },
}

impl fmt::Display for MathError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{self:?}")
    }
}

impl std::error::Error for MathError {}

/// A number with an additive identity.
pub trait Scalar: Copy + PartialOrd {
    /// The additive identity.
    const ZERO: Self;

    /// Returns the value as a `u64`.
    fn to_u64(self) -> u64;

    /// Returns the value doubled.
    fn doubled(self) -> u64 {
        self.to_u64() * 2
    }
}

impl Scalar for u32 {
    const ZERO: Self = 0;

    fn to_u64(self) -> u64 {
        u64::from(self)
    }
}

impl Scalar for u8 {
    const ZERO: Self = 0;

    fn to_u64(self) -> u64 {
        u64::from(self)
    }
}
