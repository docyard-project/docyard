//! Transformations of points and the matrices behind them.
//!
//! [`Transform`] is a generic trait with a defaulted type parameter and an
//! associated type. [`Matrix`] has const generic dimensions, and
//! [`Affine`] is an alias for the 3 by 3 case.

use crate::shapes::{Point, Vector};
use crate::units::Radians;

pub mod affine;

/// A mapping from values of type `T` to values of type `Self::Output`.
///
/// `T` defaults to [`Point`], so `impl Transform for X` describes a
/// transformation of points.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Point, Vector};
/// use docyard_demo_rs::transform::{Scale, Transform, Translate};
///
/// let shift_then_double = Translate(Vector(1.0, 0.0)).then(Scale::uniform(2.0));
/// assert_eq!(shift_then_double.apply(Point::ORIGIN), Point::new(2.0, 0.0));
/// ```
pub trait Transform<T = Point> {
    /// The type of the transformed value.
    type Output;

    /// Applies the transformation to a value.
    fn apply(&self, value: T) -> Self::Output;

    /// Chains another transformation after this one.
    ///
    /// The result applies `self` first and `next` second.
    fn then<U>(self, next: U) -> Compose<Self, U>
    where
        Self: Sized,
        U: Transform<Self::Output>,
    {
        Compose {
            first: self,
            second: next,
        }
    }
}

/// A shift by a fixed vector.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Translate(pub Vector);

/// A scaling about the origin with one factor per axis.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Scale {
    /// Factor applied to `x`.
    pub x: f64,
    /// Factor applied to `y`.
    pub y: f64,
}

impl Scale {
    /// Creates a scaling with the same factor on both axes.
    pub const fn uniform(factor: f64) -> Scale {
        Scale {
            x: factor,
            y: factor,
        }
    }
}

/// A counterclockwise rotation about the origin.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Rotate(pub Radians);

/// Two transformations applied one after the other.
///
/// Created by [`Transform::then`]. The fields are private.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Compose<A, B> {
    first: A,
    second: B,
}

impl Transform for Translate {
    type Output = Point;

    fn apply(&self, value: Point) -> Point {
        value + self.0
    }
}

impl Transform for Scale {
    type Output = Point;

    fn apply(&self, value: Point) -> Point {
        Point::new(value.x * self.x, value.y * self.y)
    }
}

impl Transform<Vector> for Scale {
    type Output = Vector;

    fn apply(&self, value: Vector) -> Vector {
        Vector(value.0 * self.x, value.1 * self.y)
    }
}

impl Transform for Rotate {
    type Output = Point;

    fn apply(&self, value: Point) -> Point {
        let (sin, cos) = self.0.sin_cos();
        Point::new(value.x * cos - value.y * sin, value.x * sin + value.y * cos)
    }
}

impl<T, A, B> Transform<T> for Compose<A, B>
where
    A: Transform<T>,
    B: Transform<A::Output>,
{
    type Output = B::Output;

    fn apply(&self, value: T) -> B::Output {
        self.second.apply(self.first.apply(value))
    }
}

/// A matrix with `R` rows and `C` columns, both fixed at compile time.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::transform::Matrix;
///
/// let m = Matrix::new([[1.0, 2.0, 3.0], [4.0, 5.0, 6.0]]);
/// let t: Matrix<3, 2> = m.transpose();
/// assert_eq!(t.rows[2], [3.0, 6.0]);
/// ```
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Matrix<const R: usize, const C: usize> {
    /// The entries, one inner array per row.
    pub rows: [[f64; C]; R],
}

impl<const R: usize, const C: usize> Matrix<R, C> {
    /// Total number of entries.
    pub const LEN: usize = R * C;

    /// Creates a matrix from its rows.
    pub const fn new(rows: [[f64; C]; R]) -> Self {
        Matrix { rows }
    }

    /// Creates a matrix filled with zeros.
    pub const fn zero() -> Self {
        Matrix {
            rows: [[0.0; C]; R],
        }
    }

    /// Returns the matrix with rows and columns swapped.
    #[must_use]
    pub fn transpose(&self) -> Matrix<C, R> {
        let mut out = Matrix::<C, R>::zero();
        for (r, row) in self.rows.iter().enumerate() {
            for (c, value) in row.iter().enumerate() {
                out.rows[c][r] = *value;
            }
        }
        out
    }

    /// Multiplies this matrix by one with `C` rows and `K` columns.
    pub fn multiply<const K: usize>(&self, rhs: &Matrix<C, K>) -> Matrix<R, K> {
        let mut out = Matrix::<R, K>::zero();
        for (r, row) in out.rows.iter_mut().enumerate() {
            for (k, entry) in row.iter_mut().enumerate() {
                *entry = (0..C).map(|c| self.rows[r][c] * rhs.rows[c][k]).sum();
            }
        }
        out
    }
}

impl<const N: usize> Matrix<N, N> {
    /// Creates the identity matrix. Available only for square matrices.
    pub fn identity() -> Self {
        let mut out = Self::zero();
        for (i, row) in out.rows.iter_mut().enumerate() {
            row[i] = 1.0;
        }
        out
    }
}

impl<const R: usize, const C: usize> Default for Matrix<R, C> {
    fn default() -> Self {
        Self::zero()
    }
}

/// A 3 by 3 matrix that encodes an affine transformation of the plane.
///
/// Build one with the functions in [`affine`].
pub type Affine = Matrix<3, 3>;

impl Transform for Affine {
    type Output = Point;

    fn apply(&self, value: Point) -> Point {
        let [a, b, _] = self.rows;
        Point::new(
            a[0] * value.x + a[1] * value.y + a[2],
            b[0] * value.x + b[1] * value.y + b[2],
        )
    }
}

/// A boxed predicate over points that may borrow from its environment.
///
/// A type alias with a lifetime parameter and a trait object.
pub type PointFilter<'a> = Box<dyn Fn(&Point) -> bool + 'a>;
