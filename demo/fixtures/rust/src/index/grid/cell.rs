//! The buckets of a [`Grid`](super::Grid).
//!
//! The third level of the [`index`](crate::index) module tree, reachable at
//! `docyard_demo_rs::index::grid::cell`.

/// How full a [`Cell`] is.
///
/// The enum is `#[non_exhaustive]`, so matches need a wildcard arm. It has a
/// unit variant, a tuple variant, and a struct variant.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum CellState {
    /// The cell holds no items.
    Empty,
    /// The cell holds this many items and has room for more.
    Occupied(usize),
    /// The cell cannot accept another item.
    Full {
        /// The most items the cell can hold.
        capacity: usize,
    },
}

/// One bucket of a grid.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::index::grid::cell::{Cell, CellState};
///
/// let mut cell = Cell::new(0, 0);
/// assert_eq!(cell.state(), CellState::Empty);
/// cell.push('a').unwrap();
/// assert_eq!(cell.state(), CellState::Occupied(1));
/// ```
#[derive(Debug, Clone, PartialEq)]
pub struct Cell<T> {
    /// The row of the cell in its grid.
    pub row: usize,
    /// The column of the cell in its grid.
    pub col: usize,
    /// The items stored in the cell, in insertion order.
    pub items: Vec<T>,
}

impl<T> Cell<T> {
    /// The most items one cell holds.
    pub const CAPACITY: usize = 16;

    /// Creates an empty cell at the given position in its grid.
    pub const fn new(row: usize, col: usize) -> Self {
        Cell {
            row,
            col,
            items: Vec::new(),
        }
    }

    /// Reports how full the cell is.
    #[doc(alias = "bucket")]
    #[must_use]
    pub fn state(&self) -> CellState {
        match self.items.len() {
            0 => CellState::Empty,
            n if n >= Self::CAPACITY => CellState::Full {
                capacity: Self::CAPACITY,
            },
            n => CellState::Occupied(n),
        }
    }

    /// Adds an item to the cell.
    ///
    /// # Errors
    ///
    /// Returns the item unchanged when the cell is already full.
    pub fn push(&mut self, item: T) -> Result<(), T> {
        if self.items.len() >= Self::CAPACITY {
            return Err(item);
        }
        self.items.push(item);
        Ok(())
    }

    /// Removes and returns every item.
    ///
    /// Available only with the `batch` feature.
    #[cfg(feature = "batch")]
    pub fn drain_all(&mut self) -> Vec<T> {
        std::mem::take(&mut self.items)
    }

    /// Returns the item count for debugging output.
    #[doc(hidden)]
    pub fn __debug_len(&self) -> usize {
        self.items.len()
    }
}
