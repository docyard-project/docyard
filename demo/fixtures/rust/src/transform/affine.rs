//! Constructors for [`Affine`] matrices.
//!
//! A nested module: its path is `docyard_demo_rs::transform::affine`.

use super::{Affine, Matrix};
use crate::shapes::Vector;
use crate::units::Radians;

/// Returns the matrix that shifts points by `offset`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Point, Vector};
/// use docyard_demo_rs::transform::{affine, Transform};
///
/// let shift = affine::translation(Vector(2.0, -1.0));
/// assert_eq!(shift.apply(Point::ORIGIN), Point::new(2.0, -1.0));
/// ```
pub fn translation(offset: Vector) -> Affine {
    Matrix::new([[1.0, 0.0, offset.0], [0.0, 1.0, offset.1], [0.0, 0.0, 1.0]])
}

/// Returns the matrix that rotates points counterclockwise about the
/// origin.
pub fn rotation(angle: impl Into<Radians>) -> Affine {
    let (sin, cos) = angle.into().sin_cos();
    Matrix::new([[cos, -sin, 0.0], [sin, cos, 0.0], [0.0, 0.0, 1.0]])
}

/// Returns the matrix that scales points about the origin.
pub fn scaling(x: f64, y: f64) -> Affine {
    Matrix::new([[x, 0.0, 0.0], [0.0, y, 0.0], [0.0, 0.0, 1.0]])
}
