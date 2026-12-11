//! Experimental batch operations.
//!
//! This module is compiled only when the `batch` feature is enabled. The
//! feature is off by default, so the module is absent from documentation
//! generated with default features.

use crate::shapes::{Point, Vector};

/// Shifts every point in place by `offset`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::batch::translate_in_place;
/// use docyard_demo_rs::shapes::Vector;
/// use docyard_demo_rs::{point, points};
///
/// let mut pts = points![(0, 0), (1, 1)];
/// translate_in_place(&mut pts, Vector(1.0, 1.0));
/// assert_eq!(pts, [point!(1, 1), point!(2, 2)]);
/// ```
pub fn translate_in_place(points: &mut [Point], offset: Vector) {
    for point in points {
        *point = *point + offset;
    }
}
