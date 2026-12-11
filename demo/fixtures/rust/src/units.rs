//! Angle units, numeric constants, and the [`Scalar`] trait.

use std::fmt;
use std::ops::{Add, Mul, Neg, Sub};
use std::sync::atomic::{AtomicUsize, Ordering};

/// Largest difference at which two coordinates count as equal.
pub const EPSILON: f64 = 1e-9;

/// One full turn, in degrees.
pub const FULL_TURN: Degrees = Degrees(360.0);

/// Suffixes used when angles are formatted, degrees first.
pub static UNIT_SUFFIXES: [&str; 2] = ["deg", "rad"];

/// Number of fractional digits used when angles are formatted.
///
/// Change it with [`set_display_precision`].
pub static DISPLAY_PRECISION: AtomicUsize = AtomicUsize::new(3);

/// Sets the number of fractional digits used when angles are formatted.
///
/// Returns the previous setting.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::units::{set_display_precision, Degrees};
///
/// let previous = set_display_precision(1);
/// assert_eq!(Degrees(90.0).to_string(), "90.0 deg");
/// set_display_precision(previous);
/// ```
pub fn set_display_precision(digits: usize) -> usize {
    DISPLAY_PRECISION.swap(digits, Ordering::Relaxed)
}

/// An angle in degrees. A tuple struct with one public field.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::units::{Degrees, Radians};
///
/// let half_turn: Radians = Degrees(180.0).into();
/// assert!((half_turn.0 - std::f64::consts::PI).abs() < 1e-12);
/// ```
#[derive(Debug, Clone, Copy, PartialEq, PartialOrd, Default)]
pub struct Degrees(pub f64);

/// An angle in radians. A tuple struct with one public field.
#[derive(Debug, Clone, Copy, PartialEq, PartialOrd, Default)]
pub struct Radians(pub f64);

impl Degrees {
    /// A quarter turn.
    pub const RIGHT: Degrees = Degrees(90.0);

    /// A half turn.
    pub const STRAIGHT: Degrees = Degrees(180.0);

    /// Wraps the angle into the range from 0 (inclusive) to 360
    /// (exclusive).
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::units::Degrees;
    ///
    /// assert_eq!(Degrees(450.0).normalized(), Degrees(90.0));
    /// assert_eq!(Degrees(-90.0).normalized(), Degrees(270.0));
    /// ```
    #[must_use]
    pub fn normalized(self) -> Degrees {
        Degrees(self.0.rem_euclid(360.0))
    }

    /// Converts the angle to radians.
    pub fn to_radians(self) -> Radians {
        Radians(self.0.to_radians())
    }
}

impl Radians {
    /// Converts the angle to degrees.
    pub fn to_degrees(self) -> Degrees {
        Degrees(self.0.to_degrees())
    }

    /// Returns the sine and cosine of the angle, in that order.
    pub fn sin_cos(self) -> (f64, f64) {
        self.0.sin_cos()
    }
}

impl From<Degrees> for Radians {
    fn from(angle: Degrees) -> Self {
        angle.to_radians()
    }
}

impl From<Radians> for Degrees {
    fn from(angle: Radians) -> Self {
        angle.to_degrees()
    }
}

impl Add for Degrees {
    type Output = Degrees;

    fn add(self, rhs: Degrees) -> Degrees {
        Degrees(self.0 + rhs.0)
    }
}

impl Neg for Degrees {
    type Output = Degrees;

    fn neg(self) -> Degrees {
        Degrees(-self.0)
    }
}

impl fmt::Display for Degrees {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let digits = DISPLAY_PRECISION.load(Ordering::Relaxed);
        write!(f, "{:.*} {}", digits, self.0, UNIT_SUFFIXES[0])
    }
}

impl fmt::Display for Radians {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let digits = DISPLAY_PRECISION.load(Ordering::Relaxed);
        write!(f, "{:.*} {}", digits, self.0, UNIT_SUFFIXES[1])
    }
}

/// A numeric type usable as a coordinate.
///
/// The trait has supertraits, associated constants, a required method,
/// and a provided method. It is implemented for `f32`, `f64`, and `i32`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::units::Scalar;
///
/// fn sum<T: Scalar>(values: &[T]) -> T {
///     values.iter().fold(T::ZERO, |acc, v| acc + *v)
/// }
///
/// assert_eq!(sum(&[1, 2, 3]), 6);
/// assert_eq!(sum::<f64>(&[]), 0.0);
/// ```
pub trait Scalar:
    Copy + PartialOrd + Add<Output = Self> + Sub<Output = Self> + Mul<Output = Self>
{
    /// The additive identity.
    const ZERO: Self;

    /// The multiplicative identity.
    const ONE: Self;

    /// Converts the value to `f64`, possibly losing precision.
    fn to_f64(self) -> f64;

    /// Returns the value multiplied by itself.
    fn squared(self) -> Self {
        self * self
    }
}

macro_rules! impl_scalar {
    ($($ty:ty => $zero:expr, $one:expr;)*) => {
        $(
            impl Scalar for $ty {
                const ZERO: Self = $zero;
                const ONE: Self = $one;

                fn to_f64(self) -> f64 {
                    self as f64
                }
            }
        )*
    };
}

impl_scalar! {
    f32 => 0.0, 1.0;
    f64 => 0.0, 1.0;
    i32 => 0, 1;
}

/// Reports whether two values differ by at most [`EPSILON`].
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::units::approx_eq;
///
/// assert!(approx_eq(0.1 + 0.2, 0.3));
/// assert!(!approx_eq(1.0, 1.001));
/// ```
pub fn approx_eq(a: f64, b: f64) -> bool {
    (a - b).abs() <= EPSILON
}
