//! Polygons that borrow their vertices.
//!
//! [`Polygon`] carries a lifetime parameter, and [`Edges`] is the iterator
//! its [`edges`](Polygon::edges) method returns.

use super::{Area, Bounded, Point, Rect};
use crate::error::{GeometryError, Result};

/// A simple polygon over a borrowed slice of vertices.
///
/// The lifetime `'a` ties the polygon to the slice it was created from.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::points;
/// use docyard_demo_rs::shapes::{Area, Polygon};
///
/// let vertices = points![(0, 0), (4, 0), (0, 3)];
/// let triangle = Polygon::new(&vertices)?;
/// assert_eq!(triangle.area(), 6.0);
/// assert_eq!(triangle.perimeter(), 12.0);
/// # Ok::<(), docyard_demo_rs::GeometryError>(())
/// ```
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Polygon<'a> {
    vertices: &'a [Point],
}

impl<'a> Polygon<'a> {
    /// Fewest vertices a polygon can have.
    pub const MIN_VERTICES: usize = 3;

    /// Creates a polygon from its vertices, listed in order around the
    /// boundary.
    ///
    /// # Errors
    ///
    /// Returns [`GeometryError::TooFewVertices`] if the slice holds fewer
    /// than [`MIN_VERTICES`](Self::MIN_VERTICES) points.
    pub fn new(vertices: &'a [Point]) -> Result<Self> {
        if vertices.len() < Self::MIN_VERTICES {
            return Err(GeometryError::TooFewVertices {
                required: Self::MIN_VERTICES,
                found: vertices.len(),
            });
        }
        Ok(Polygon { vertices })
    }

    /// Returns the vertices the polygon was created from.
    pub fn vertices(&self) -> &'a [Point] {
        self.vertices
    }

    /// Returns an iterator over the edges, each as a pair of end points.
    ///
    /// The last edge closes the polygon by joining the last vertex to the
    /// first.
    pub fn edges(&self) -> Edges<'a> {
        Edges {
            vertices: self.vertices,
            next: 0,
        }
    }

    /// Returns the signed area: positive for counterclockwise vertex
    /// order, negative for clockwise order.
    pub fn signed_area(&self) -> f64 {
        self.edges()
            .map(|(a, b)| a.x * b.y - b.x * a.y)
            .sum::<f64>()
            / 2.0
    }
}

impl Area for Polygon<'_> {
    fn area(&self) -> f64 {
        self.signed_area().abs()
    }

    fn perimeter(&self) -> f64 {
        self.edges().map(|(a, b)| a.distance_to(&b)).sum()
    }
}

impl Bounded for Polygon<'_> {
    type Bounds = Rect;

    fn bounds(&self) -> Rect {
        let first = self.vertices[0];
        let (low, high) = self.vertices.iter().fold((first, first), |(low, high), p| {
            (
                Point::new(low.x.min(p.x), low.y.min(p.y)),
                Point::new(high.x.max(p.x), high.y.max(p.y)),
            )
        });
        Rect::from_corners(low, high)
    }
}

impl<'a> IntoIterator for &Polygon<'a> {
    type Item = (Point, Point);
    type IntoIter = Edges<'a>;

    fn into_iter(self) -> Edges<'a> {
        self.edges()
    }
}

/// An iterator over the edges of a [`Polygon`].
///
/// Created by [`Polygon::edges`].
#[derive(Debug, Clone)]
pub struct Edges<'a> {
    vertices: &'a [Point],
    next: usize,
}

impl Iterator for Edges<'_> {
    type Item = (Point, Point);

    fn next(&mut self) -> Option<Self::Item> {
        let count = self.vertices.len();
        if self.next >= count {
            return None;
        }
        let edge = (self.vertices[self.next], self.vertices[(self.next + 1) % count]);
        self.next += 1;
        Some(edge)
    }

    fn size_hint(&self) -> (usize, Option<usize>) {
        let left = self.vertices.len() - self.next;
        (left, Some(left))
    }
}

impl ExactSizeIterator for Edges<'_> {}
