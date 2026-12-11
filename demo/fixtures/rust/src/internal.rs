//! Private helpers. Public items defined here are re-exported from the
//! crate root.

use crate::units::EPSILON;

/// Absolute and relative limits for approximate comparisons.
///
/// The type is defined in a private module and re-exported from the crate
/// root, so its documented path is `docyard_demo_rs::Tolerance`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::Tolerance;
///
/// let tolerance = Tolerance::default();
/// assert!(tolerance.matches(1.0, 1.0 + 1e-12));
/// assert!(!tolerance.matches(1.0, 1.1));
/// ```
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Tolerance {
    /// Largest accepted absolute difference.
    pub absolute: f64,
    /// Largest accepted difference relative to the larger magnitude.
    pub relative: f64,
}

impl Tolerance {
    /// Reports whether two values are equal within this tolerance.
    pub fn matches(&self, a: f64, b: f64) -> bool {
        let diff = (a - b).abs();
        diff <= self.absolute || diff <= self.relative * a.abs().max(b.abs())
    }
}

impl Default for Tolerance {
    /// Returns a tolerance of [`EPSILON`] for both limits.
    fn default() -> Self {
        Tolerance {
            absolute: EPSILON,
            relative: EPSILON,
        }
    }
}

/// Crate-private helper. It never appears in the documentation.
pub(crate) fn all_finite(values: &[f64]) -> bool {
    values.iter().all(|v| v.is_finite())
}
