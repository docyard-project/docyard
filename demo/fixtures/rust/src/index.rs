//! Spatial indexes for finding shapes inside a window.
//!
//! The module tree is three levels deep on purpose: this module holds the
//! [`SpatialIndex`] trait, [`grid`] holds a fixed-size [`Grid`], and
//! [`grid::cell`] holds the [`Cell`](grid::cell::Cell) buckets the grid is
//! made of.
//!
//! # Examples
//!
//! ```
//! use docyard_demo_rs::index::{Grid, SpatialIndex};
//! use docyard_demo_rs::point;
//! use docyard_demo_rs::shapes::{Circle, Rect};
//!
//! let mut grid: Grid<Circle> = Grid::new(point!(0, 0), 10.0);
//! grid.insert(Circle::new(point!(5, 5), 1.0).unwrap()).unwrap();
//! grid.insert(Circle::new(point!(55, 55), 1.0).unwrap()).unwrap();
//!
//! let window = Rect::from_corners(point!(0, 0), point!(20, 20));
//! assert_eq!(grid.query(&window).count(), 1);
//! ```

pub mod grid;

pub use grid::Grid;

use crate::shapes::{Area, Circle, Point, Rect};

/// A shape that has a single reference position, such as its center.
///
/// Indexes use the position to decide which bucket stores a shape.
pub trait Placed: Area {
    /// Returns the position used for indexing.
    fn position(&self) -> Point;
}

impl Placed for Circle {
    fn position(&self) -> Point {
        self.center
    }
}

impl Placed for Rect {
    fn position(&self) -> Point {
        self.center()
    }
}

/// A collection that finds shapes inside a rectangular window.
///
/// The trait has a lifetime parameter, a `where` clause, an associated type
/// that borrows from the index, an associated constant with a default, and
/// default methods built on the required ones.
///
/// # Examples
///
/// A minimal implementation that scans a slice:
///
/// ```
/// use docyard_demo_rs::index::{Placed, SpatialIndex};
/// use docyard_demo_rs::shapes::{Circle, Rect};
///
/// struct Scan<'a>(&'a [Circle]);
///
/// impl<'a> SpatialIndex<'a, Circle> for Scan<'a> {
///     type Query = std::vec::IntoIter<&'a Circle>;
///
///     fn query(&'a self, window: &Rect) -> Self::Query {
///         let hits: Vec<&Circle> = self
///             .0
///             .iter()
///             .filter(|c| window.contains(&c.position()))
///             .collect();
///         hits.into_iter()
///     }
///
///     fn len(&self) -> usize {
///         self.0.len()
///     }
/// }
///
/// assert!(Scan(&[]).is_empty());
/// ```
pub trait SpatialIndex<'a, T>
where
    T: Placed + 'a,
{
    /// The iterator returned by [`query`](SpatialIndex::query).
    type Query: Iterator<Item = &'a T>;

    /// A short name used in diagnostics.
    const NAME: &'static str = "spatial index";

    /// Returns the shapes whose position lies inside `window`.
    fn query(&'a self, window: &Rect) -> Self::Query;

    /// Returns the number of stored shapes.
    fn len(&self) -> usize;

    /// Reports whether the index stores no shapes.
    fn is_empty(&self) -> bool {
        self.len() == 0
    }
}
