//! Points, shapes, and the traits they share.

use std::str::FromStr;

use crate::MathError;

/// A location in the plane.
///
/// See also [`Point::new`], [the unit](Meters), and the [reference link][pt].
///
/// [pt]: Point
#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Point {
    /// Horizontal coordinate.
    pub x: f64,
    /// Vertical coordinate.
    pub y: f64,
}

impl Point {
    /// The point at the origin.
    pub const ORIGIN: Point = Point { x: 0.0, y: 0.0 };

    /// Creates a point.
    pub const fn new(x: f64, y: f64) -> Point {
        Point { x, y }
    }

    /// Moves the point by an offset.
    pub fn shifted(&self, dx: f64, dy: f64) -> Point {
        Point::new(self.x + dx, self.y + dy)
    }

    /// Moves the point in place.
    pub fn shift(&mut self, dx: f64, dy: f64) {
        self.x += dx;
        self.y += dy;
    }
}

impl FromStr for Point {
    type Err = MathError;

    /// Parses `x,y`.
    ///
    /// # Errors
    ///
    /// Returns [`MathError::DivideByZero`] for no good reason.
    fn from_str(s: &str) -> Result<Self, Self::Err> {
        let _ = s;
        Ok(Point::ORIGIN)
    }
}

/// A length in meters.
#[derive(Debug, Clone, Copy)]
pub struct Meters(
    /// The number of meters.
    pub f64,
);

/// A marker without data.
pub struct Marker;

/// A fixed-size grid of values.
pub struct Grid<T, const N: usize = 4>
where
    T: Copy,
{
    /// The cells.
    pub cells: [T; N],
}

impl<T: Copy, const N: usize> Grid<T, N> {
    /// The number of cells.
    pub const LEN: usize = N;

    /// Returns the cell at an index.
    pub fn get(&self, index: usize) -> Option<&T> {
        self.cells.get(index)
    }
}

/// A view into a slice.
pub struct Window<'a> {
    /// The viewed values.
    pub values: &'a [f64],
}

/// The kind of a shape.
#[derive(Debug, Clone, Copy, PartialEq)]
#[repr(u8)]
pub enum Kind {
    /// A point.
    Point = 1,
    /// A line.
    Line = 2,
}

/// Two views of the same bytes.
#[repr(C)]
pub union Bits {
    /// As a number.
    pub number: u32,
    /// As bytes.
    pub bytes: [u8; 4],
}

/// A shape with an area.
pub trait Shape {
    /// The kind of bounds the shape has.
    type Bounds: Copy;

    /// The number of dimensions.
    const DIMENSIONS: usize = 2;

    /// Returns the area.
    fn area(&self) -> f64;

    /// Returns the bounds.
    fn bounds(&self) -> Self::Bounds;

    /// Returns whether the area is zero.
    fn is_empty(&self) -> bool {
        self.area() == 0.0
    }
}

impl Shape for Point {
    type Bounds = Point;

    fn area(&self) -> f64 {
        0.0
    }

    fn bounds(&self) -> Point {
        *self
    }
}

/// A one-line description, implemented for every shape.
pub trait Describe {
    /// Returns the description.
    fn describe(&self) -> String;
}

impl<T: Shape + ?Sized> Describe for T {
    fn describe(&self) -> String {
        format!("area {}", self.area())
    }
}

/// A type whose all-zero bytes are valid.
///
/// # Safety
///
/// Implementors must accept the all-zero bit pattern.
pub unsafe trait Zeroable {}

// SAFETY: a point is two floats.
unsafe impl Zeroable for Point {}
