//! A small 2D geometry toolkit used to demonstrate Rust API extraction.
//!
//! The crate models points, vectors, and simple shapes the way a real
//! library would, and every module is written to exercise a different part
//! of what a reader expects from generated API documentation.
//!
//! - [`shapes`] holds the data types: structs of every flavor, enums, a
//!   union, and the [`Area`](shapes::Area) trait family.
//! - [`transform`] holds a generic trait with an associated type and a
//!   matrix type with const generic dimensions.
//! - [`units`] holds angle newtypes, constants, and statics.
//! - [`ops`] holds free functions, including `const`, `async`, `unsafe`,
//!   and `extern "C"` functions.
//! - [`index`] holds a spatial index trait and a grid, in a module tree
//!   three levels deep.
//! - [`error`] holds the error enum and the crate-wide [`Result`] alias.
//! - [`wkt`] is compiled only with the `wkt` feature, which is on by
//!   default.
//!
//! # Examples
//!
//! ```
//! use docyard_demo_rs::prelude::*;
//!
//! let rect = Rect::from_corners(Point::new(0.0, 0.0), Point::new(4.0, 3.0));
//! assert_eq!(rect.area(), 12.0);
//! assert!(rect.contains(&point!(1, 1)));
//! ```
//!
//! # Feature flags
//!
//! | Feature | Default | Effect                                  |
//! | ------- | ------- | --------------------------------------- |
//! | `wkt`   | yes     | Enables the [`wkt`] module.             |
//! | `batch` | no      | Enables experimental batch operations.  |

#![warn(missing_docs)]

pub mod error;
pub mod index;
pub mod ops;
pub mod shapes;
pub mod transform;
pub mod units;

#[cfg(feature = "wkt")]
pub mod wkt;

#[cfg(feature = "batch")]
pub mod batch;

mod internal;

pub use error::{GeometryError, Result};
pub use internal::Tolerance;

/// The most commonly used items, for glob import.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::prelude::*;
///
/// let unit = Circle::unit();
/// assert!(unit.area() > 3.14);
/// ```
pub mod prelude {
    pub use crate::point;
    pub use crate::shapes::{Area, Circle, Point, Rect, Shape, Vector};
    pub use crate::transform::Transform;
    pub use crate::units::{Degrees, Radians};
}

/// Creates a [`Point`](shapes::Point) from two numeric expressions.
///
/// Both arguments are converted to `f64` with `as`, so integer literals
/// are accepted. With no arguments the macro expands to the origin.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::point;
/// use docyard_demo_rs::shapes::Point;
///
/// assert_eq!(point!(3, 4), Point::new(3.0, 4.0));
/// assert_eq!(point!(), Point::ORIGIN);
/// ```
#[macro_export]
macro_rules! point {
    () => {
        $crate::shapes::Point::ORIGIN
    };
    ($x:expr, $y:expr $(,)?) => {
        $crate::shapes::Point::new($x as f64, $y as f64)
    };
}

/// Creates a `Vec` of points from a list of `(x, y)` pairs.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::points;
///
/// let triangle = points![(0, 0), (4, 0), (0, 3)];
/// assert_eq!(triangle.len(), 3);
/// ```
#[macro_export]
macro_rules! points {
    ($(($x:expr, $y:expr)),* $(,)?) => {
        ::std::vec![$($crate::point!($x, $y)),*]
    };
}
