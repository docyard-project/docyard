//! Points, vectors, and shapes.
//!
//! The module covers every struct flavor (named fields in [`Point`], tuple
//! fields in [`Vector`], no fields in [`Origin`]), enums with unit, tuple,
//! and struct variants ([`Shape`]), an enum with explicit discriminants
//! ([`Quadrant`]), a union ([`RawCoord`]), and several traits.

use std::fmt;
use std::ops::{Add, Mul, Neg, Sub};
use std::str::FromStr;

use crate::error::{GeometryError, ParseError, Result};
use crate::internal::all_finite;

pub mod polygon;

pub use polygon::Polygon;

/// A location in the plane. A struct with named public fields.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Point, Vector};
///
/// let a = Point::new(1.0, 2.0);
/// let b = a + Vector(3.0, 4.0);
/// assert_eq!(b, Point::new(4.0, 6.0));
/// assert_eq!(a.distance_to(&b), 5.0);
/// ```
#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Point {
    /// Horizontal coordinate.
    pub x: f64,
    /// Vertical coordinate.
    pub y: f64,
}

impl Point {
    /// The point at `(0, 0)`. An associated constant.
    pub const ORIGIN: Point = Point { x: 0.0, y: 0.0 };

    /// Creates a point from its coordinates. A `const fn`.
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::shapes::Point;
    ///
    /// const CORNER: Point = Point::new(4.0, 3.0);
    /// assert_eq!(CORNER.x, 4.0);
    /// ```
    pub const fn new(x: f64, y: f64) -> Point {
        Point { x, y }
    }

    /// Creates a point after checking that both coordinates are finite.
    ///
    /// # Errors
    ///
    /// Returns [`GeometryError::NotFinite`] with the offending value if a
    /// coordinate is infinite or not a number.
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::shapes::Point;
    ///
    /// assert!(Point::try_new(1.0, 2.0).is_ok());
    /// assert!(Point::try_new(f64::NAN, 2.0).is_err());
    /// ```
    pub fn try_new(x: f64, y: f64) -> Result<Point> {
        for value in [x, y] {
            if !value.is_finite() {
                return Err(GeometryError::NotFinite(value));
            }
        }
        Ok(Point { x, y })
    }

    /// Returns the Euclidean distance to another point.
    pub fn distance_to(&self, other: &Point) -> f64 {
        (*other - *self).length()
    }

    /// Returns the point halfway between `self` and `other`.
    #[must_use]
    pub fn midpoint(&self, other: &Point) -> Point {
        Point::new((self.x + other.x) / 2.0, (self.y + other.y) / 2.0)
    }

    /// Returns the Euclidean distance to another point.
    #[deprecated(since = "0.2.0", note = "use `distance_to` instead")]
    pub fn dist(&self, other: &Point) -> f64 {
        self.distance_to(other)
    }
}

impl Add<Vector> for Point {
    type Output = Point;

    fn add(self, rhs: Vector) -> Point {
        Point::new(self.x + rhs.0, self.y + rhs.1)
    }
}

impl Sub for Point {
    type Output = Vector;

    /// Returns the vector that points from `rhs` to `self`.
    fn sub(self, rhs: Point) -> Vector {
        Vector(self.x - rhs.x, self.y - rhs.y)
    }
}

impl From<(f64, f64)> for Point {
    fn from((x, y): (f64, f64)) -> Self {
        Point::new(x, y)
    }
}

impl From<Origin> for Point {
    fn from(_: Origin) -> Self {
        Point::ORIGIN
    }
}

impl fmt::Display for Point {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "({}, {})", self.x, self.y)
    }
}

impl FromStr for Point {
    type Err = ParseError;

    /// Parses text of the form `(x, y)`.
    ///
    /// # Errors
    ///
    /// Returns a [`ParseError`] if the parentheses or the comma are
    /// missing, or if a coordinate is not a number.
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::shapes::Point;
    ///
    /// let p: Point = "(1.5, -2)".parse().unwrap();
    /// assert_eq!(p, Point::new(1.5, -2.0));
    /// ```
    fn from_str(s: &str) -> std::result::Result<Self, Self::Err> {
        let inner = s
            .trim()
            .strip_prefix('(')
            .and_then(|rest| rest.strip_suffix(')'))
            .ok_or_else(|| ParseError::new(s, 0))?;
        let (x, y) = inner
            .split_once(',')
            .ok_or_else(|| ParseError::new(s, s.len()))?;
        let parse = |part: &str| {
            part.trim()
                .parse::<f64>()
                .map_err(|_| ParseError::new(s, s.find(part.trim()).unwrap_or(0)))
        };
        Ok(Point::new(parse(x)?, parse(y)?))
    }
}

/// A displacement in the plane. A tuple struct with two public fields.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::Vector;
///
/// let v = Vector(3.0, 4.0);
/// assert_eq!(v.length(), 5.0);
/// assert_eq!((v * 2.0).length(), 10.0);
/// ```
#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Vector(
    /// Horizontal component.
    pub f64,
    /// Vertical component.
    pub f64,
);

impl Vector {
    /// Returns the Euclidean length.
    pub fn length(self) -> f64 {
        self.0.hypot(self.1)
    }

    /// Returns the dot product with another vector.
    pub fn dot(self, other: Vector) -> f64 {
        self.0 * other.0 + self.1 * other.1
    }

    /// Returns a vector of length one that points the same way.
    ///
    /// # Panics
    ///
    /// Panics if the vector has zero length.
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::shapes::Vector;
    ///
    /// assert_eq!(Vector(0.0, 2.0).normalized(), Vector(0.0, 1.0));
    /// ```
    ///
    /// ```should_panic
    /// use docyard_demo_rs::shapes::Vector;
    ///
    /// let _ = Vector(0.0, 0.0).normalized();
    /// ```
    #[must_use]
    #[track_caller]
    pub fn normalized(self) -> Vector {
        let length = self.length();
        assert!(length > 0.0, "cannot normalize a zero-length vector");
        Vector(self.0 / length, self.1 / length)
    }
}

impl Mul<f64> for Vector {
    type Output = Vector;

    fn mul(self, rhs: f64) -> Vector {
        Vector(self.0 * rhs, self.1 * rhs)
    }
}

impl Neg for Vector {
    type Output = Vector;

    fn neg(self) -> Vector {
        Vector(-self.0, -self.1)
    }
}

/// A marker for the point at `(0, 0)`. A unit struct.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Origin, Point};
///
/// assert_eq!(Point::from(Origin), Point::ORIGIN);
/// ```
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub struct Origin;

/// The width and height of an axis-aligned box.
#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Size {
    /// Horizontal extent.
    pub width: f64,
    /// Vertical extent.
    pub height: f64,
}

/// An axis-aligned rectangle.
#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Rect {
    /// The corner with the smallest coordinates.
    pub origin: Point,
    /// The extent along both axes.
    pub size: Size,
}

impl Rect {
    /// Creates the smallest rectangle that contains both points.
    ///
    /// The points may be any two opposite corners, in either order.
    ///
    /// # Examples
    ///
    /// ```
    /// use docyard_demo_rs::shapes::{Point, Rect};
    ///
    /// let rect = Rect::from_corners(Point::new(4.0, 0.0), Point::new(0.0, 3.0));
    /// assert_eq!(rect.origin, Point::ORIGIN);
    /// assert_eq!(rect.size.width, 4.0);
    /// ```
    pub fn from_corners(a: Point, b: Point) -> Rect {
        Rect {
            origin: Point::new(a.x.min(b.x), a.y.min(b.y)),
            size: Size {
                width: (a.x - b.x).abs(),
                height: (a.y - b.y).abs(),
            },
        }
    }

    /// Reports whether a point lies inside the rectangle or on its edge.
    pub fn contains(&self, point: &Point) -> bool {
        let max = self.max();
        (self.origin.x..=max.x).contains(&point.x) && (self.origin.y..=max.y).contains(&point.y)
    }

    /// Returns the corner with the largest coordinates.
    pub fn max(&self) -> Point {
        self.origin + Vector(self.size.width, self.size.height)
    }

    /// Returns the center of the rectangle.
    pub fn center(&self) -> Point {
        self.origin.midpoint(&self.max())
    }

    /// Returns the overlap of two rectangles, or `None` if they are
    /// disjoint.
    ///
    /// Rectangles that only touch along an edge overlap in a rectangle
    /// with zero width or height.
    pub fn intersection(&self, other: &Rect) -> Option<Rect> {
        let low = Point::new(
            self.origin.x.max(other.origin.x),
            self.origin.y.max(other.origin.y),
        );
        let (a, b) = (self.max(), other.max());
        let high = Point::new(a.x.min(b.x), a.y.min(b.y));
        (low.x <= high.x && low.y <= high.y).then(|| Rect::from_corners(low, high))
    }
}

/// A circle given by its center and radius.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Circle {
    /// Center of the circle.
    pub center: Point,
    /// Radius. Never negative for circles made with [`Circle::new`].
    pub radius: f64,
}

impl Circle {
    /// Creates a circle after validating its radius.
    ///
    /// # Errors
    ///
    /// Returns [`GeometryError::Degenerate`] if `radius` is negative, and
    /// [`GeometryError::NotFinite`] if the radius or a coordinate of the
    /// center is infinite or not a number.
    pub fn new(center: Point, radius: f64) -> Result<Circle> {
        if !all_finite(&[center.x, center.y]) {
            return Err(GeometryError::NotFinite(f64::NAN));
        }
        if !radius.is_finite() {
            return Err(GeometryError::NotFinite(radius));
        }
        if radius < 0.0 {
            return Err(GeometryError::Degenerate);
        }
        Ok(Circle { center, radius })
    }

    /// Returns the circle of radius one around the origin.
    pub const fn unit() -> Circle {
        Circle {
            center: Point::ORIGIN,
            radius: 1.0,
        }
    }

    /// Reports whether a point lies inside the circle or on its boundary.
    pub fn contains(&self, point: &Point) -> bool {
        self.center.distance_to(point) <= self.radius
    }
}

/// Any shape this crate knows about.
///
/// The enum has a unit variant, tuple variants, and a struct variant.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Area, Circle, Point, Shape, Size};
///
/// let shapes = [
///     Shape::Empty,
///     Shape::Circle(Circle::unit()),
///     Shape::Rect { origin: Point::ORIGIN, size: Size { width: 2.0, height: 3.0 } },
/// ];
/// let total: f64 = shapes.iter().map(Area::area).sum();
/// assert!((total - (std::f64::consts::PI + 6.0)).abs() < 1e-12);
/// ```
#[derive(Debug, Clone, PartialEq, Default)]
pub enum Shape {
    /// No shape at all. A unit variant.
    #[default]
    Empty,
    /// A circle. A tuple variant with one field.
    Circle(Circle),
    /// A line segment between two points. A tuple variant with two fields.
    Segment(Point, Point),
    /// An axis-aligned rectangle. A struct variant.
    Rect {
        /// The corner with the smallest coordinates.
        origin: Point,
        /// The extent along both axes.
        size: Size,
    },
}

impl From<Circle> for Shape {
    fn from(circle: Circle) -> Self {
        Shape::Circle(circle)
    }
}

impl From<Rect> for Shape {
    fn from(rect: Rect) -> Self {
        Shape::Rect {
            origin: rect.origin,
            size: rect.size,
        }
    }
}

/// One quarter of the plane. An enum with explicit discriminants.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Point, Quadrant};
///
/// assert_eq!(Quadrant::of(&Point::new(-1.0, 2.0)), Some(Quadrant::Second));
/// assert_eq!(Quadrant::of(&Point::new(0.0, 2.0)), None);
/// assert_eq!(Quadrant::Third as u8, 3);
/// ```
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
#[repr(u8)]
pub enum Quadrant {
    /// Positive `x`, positive `y`.
    First = 1,
    /// Negative `x`, positive `y`.
    Second = 2,
    /// Negative `x`, negative `y`.
    Third = 3,
    /// Positive `x`, negative `y`.
    Fourth = 4,
}

impl Quadrant {
    /// Returns the quadrant that contains a point, or `None` if the point
    /// lies on an axis.
    pub fn of(point: &Point) -> Option<Quadrant> {
        match (point.x, point.y) {
            (x, y) if x > 0.0 && y > 0.0 => Some(Quadrant::First),
            (x, y) if x < 0.0 && y > 0.0 => Some(Quadrant::Second),
            (x, y) if x < 0.0 && y < 0.0 => Some(Quadrant::Third),
            (x, y) if x > 0.0 && y < 0.0 => Some(Quadrant::Fourth),
            _ => None,
        }
    }
}

/// A pair of coordinates viewed either as two fields or as an array.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Point, RawCoord};
///
/// let raw = RawCoord { point: Point::new(1.0, 2.0) };
/// // SAFETY: both fields are plain `f64` pairs with the same layout.
/// assert_eq!(unsafe { raw.array }, [1.0, 2.0]);
/// ```
#[derive(Clone, Copy)]
#[repr(C)]
pub union RawCoord {
    /// The coordinates as a point.
    pub point: PointRepr,
    /// The coordinates as an array, `x` first.
    pub array: [f64; 2],
}

/// The layout of a point as seen through [`RawCoord`]. A type alias.
pub type PointRepr = Point;

/// A shape with a measurable interior.
///
/// The trait has two required methods and one provided method. It is
/// dyn compatible, so `&dyn Area` and `Box<dyn Area>` work.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Area, Circle, Rect};
///
/// let shapes: Vec<Box<dyn Area>> = vec![Box::new(Circle::unit()), Box::new(Rect::default())];
/// assert_eq!(shapes.len(), 2);
/// assert!(shapes[0].compactness() > 0.99);
/// ```
pub trait Area {
    /// Returns the enclosed area.
    fn area(&self) -> f64;

    /// Returns the length of the boundary.
    fn perimeter(&self) -> f64;

    /// Returns how close the shape is to a circle, from 0 to 1.
    ///
    /// The value is the isoperimetric quotient. Shapes without a boundary
    /// score 0.
    fn compactness(&self) -> f64 {
        let perimeter = self.perimeter();
        if perimeter == 0.0 {
            0.0
        } else {
            4.0 * std::f64::consts::PI * self.area() / (perimeter * perimeter)
        }
    }
}

impl Area for Circle {
    fn area(&self) -> f64 {
        std::f64::consts::PI * self.radius * self.radius
    }

    fn perimeter(&self) -> f64 {
        2.0 * std::f64::consts::PI * self.radius
    }
}

impl Area for Rect {
    fn area(&self) -> f64 {
        self.size.width * self.size.height
    }

    fn perimeter(&self) -> f64 {
        2.0 * (self.size.width + self.size.height)
    }
}

impl Area for Shape {
    fn area(&self) -> f64 {
        match self {
            Shape::Empty | Shape::Segment(..) => 0.0,
            Shape::Circle(circle) => circle.area(),
            Shape::Rect { size, .. } => size.width * size.height,
        }
    }

    fn perimeter(&self) -> f64 {
        match self {
            Shape::Empty => 0.0,
            Shape::Segment(a, b) => 2.0 * a.distance_to(b),
            Shape::Circle(circle) => circle.perimeter(),
            Shape::Rect { size, .. } => 2.0 * (size.width + size.height),
        }
    }
}

/// A shape that fits inside a simpler enclosing shape.
///
/// The trait has an associated type with a bound, an associated constant
/// with a default, and a required method.
pub trait Bounded {
    /// The enclosing shape.
    type Bounds: Area;

    /// Number of dimensions the bounds span.
    const DIMENSIONS: usize = 2;

    /// Returns the smallest enclosing shape of type [`Self::Bounds`].
    fn bounds(&self) -> Self::Bounds;
}

impl Bounded for Circle {
    type Bounds = Rect;

    fn bounds(&self) -> Rect {
        let reach = Vector(self.radius, self.radius);
        Rect::from_corners(self.center + -reach, self.center + reach)
    }
}

impl Bounded for Rect {
    type Bounds = Rect;

    fn bounds(&self) -> Rect {
        *self
    }
}

/// A one-line description for log output.
///
/// The trait is implemented for every type that implements [`Area`]
/// through a blanket implementation, including trait objects.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Circle, Describe};
///
/// assert_eq!(Circle::unit().describe(), "area 3.142, perimeter 6.283");
/// ```
pub trait Describe {
    /// Returns the description.
    fn describe(&self) -> String;
}

impl<T: Area + ?Sized> Describe for T {
    fn describe(&self) -> String {
        format!("area {:.3}, perimeter {:.3}", self.area(), self.perimeter())
    }
}

/// A type whose bytes can be copied freely. An `unsafe` trait.
///
/// # Safety
///
/// Implementors must contain no padding, no pointers, and no fields with
/// invalid bit patterns. [`points_from_raw`](crate::ops::points_from_raw)
/// relies on this.
pub unsafe trait Pod: Copy + 'static {}

// SAFETY: `Point` is two `f64` fields, and `Vector` likewise.
unsafe impl Pod for Point {}
unsafe impl Pod for Vector {}
