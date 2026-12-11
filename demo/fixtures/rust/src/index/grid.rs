//! A uniform grid of buckets.
//!
//! The second level of the [`index`](crate::index) module tree. The grid
//! itself lives here; its buckets are in the nested [`cell`] module.

pub mod cell;

use cell::Cell;

use super::{Placed, SpatialIndex};
use crate::shapes::{Point, Rect};

/// A fixed grid of `W` by `H` square cells covering part of the plane.
///
/// The width and height default to 8 cells, and the element type must have
/// a position. The grid's geometry is public so callers can draw it; the
/// cells are reached through [`Grid::cell`].
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::index::Grid;
/// use docyard_demo_rs::point;
/// use docyard_demo_rs::shapes::Circle;
///
/// let mut grid: Grid<Circle, 4, 4> = Grid::new(point!(0, 0), 5.0);
/// let slot = grid.insert(Circle::unit()).unwrap();
/// assert_eq!(slot, (0, 0));
/// ```
#[derive(Debug, Clone)]
pub struct Grid<T, const W: usize = 8, const H: usize = 8>
where
    T: Placed,
{
    /// The corner with the smallest coordinates.
    pub origin: Point,
    /// The side length of one cell.
    pub cell_size: f64,
    cells: Vec<Cell<T>>,
}

impl<T, const W: usize, const H: usize> Grid<T, W, H>
where
    T: Placed,
{
    /// The number of cells in the grid.
    pub const CELLS: usize = W * H;

    /// Creates an empty grid anchored at `origin`.
    ///
    /// # Panics
    ///
    /// Panics if `cell_size` is not a positive, finite number.
    pub fn new(origin: Point, cell_size: f64) -> Self {
        assert!(
            cell_size.is_finite() && cell_size > 0.0,
            "cell size must be positive"
        );
        let cells = (0..H)
            .flat_map(|row| (0..W).map(move |col| Cell::new(row, col)))
            .collect();
        Grid {
            origin,
            cell_size,
            cells,
        }
    }

    /// Returns the rectangle the grid covers.
    pub fn bounds(&self) -> Rect {
        let max = Point::new(
            self.origin.x + self.cell_size * W as f64,
            self.origin.y + self.cell_size * H as f64,
        );
        Rect::from_corners(self.origin, max)
    }

    /// Stores `item` in the cell that contains its position.
    ///
    /// Returns the `(row, col)` of the cell on success.
    ///
    /// # Errors
    ///
    /// Returns the item unchanged if its position lies outside the grid or
    /// the target cell is full.
    pub fn insert(&mut self, item: T) -> Result<(usize, usize), T> {
        let Some((row, col)) = self.slot_of(&item.position()) else {
            return Err(item);
        };
        match self.cells[row * W + col].push(item) {
            Ok(()) => Ok((row, col)),
            Err(item) => Err(item),
        }
    }

    /// Returns the cell at `row` and `col`, or `None` outside the grid.
    pub fn cell(&self, row: usize, col: usize) -> Option<&Cell<T>> {
        (row < H && col < W).then(|| &self.cells[row * W + col])
    }

    fn slot_of(&self, point: &Point) -> Option<(usize, usize)> {
        if !self.bounds().contains(point) {
            return None;
        }
        let col = (((point.x - self.origin.x) / self.cell_size) as usize).min(W - 1);
        let row = (((point.y - self.origin.y) / self.cell_size) as usize).min(H - 1);
        Some((row, col))
    }
}

impl<'a, T, const W: usize, const H: usize> SpatialIndex<'a, T> for Grid<T, W, H>
where
    T: Placed + 'a,
{
    type Query = std::vec::IntoIter<&'a T>;

    const NAME: &'static str = "uniform grid";

    fn query(&'a self, window: &Rect) -> Self::Query {
        let hits: Vec<&T> = self
            .cells
            .iter()
            .flat_map(|cell| cell.items.iter())
            .filter(|item| window.contains(&item.position()))
            .collect();
        hits.into_iter()
    }

    fn len(&self) -> usize {
        self.cells.iter().map(|cell| cell.items.len()).sum()
    }
}
