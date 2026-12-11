//! Error types and the crate-wide [`Result`] alias.

use std::error::Error;
use std::fmt;

/// A specialized result type for geometry operations.
///
/// The error type defaults to [`GeometryError`] and can be overridden,
/// which is how the parsing functions return [`ParseError`].
pub type Result<T, E = GeometryError> = std::result::Result<T, E>;

/// The error returned when a geometric construction is impossible.
///
/// The enum is marked `#[non_exhaustive]`, so matches need a wildcard arm.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::shapes::{Circle, Point};
/// use docyard_demo_rs::GeometryError;
///
/// let err = Circle::new(Point::ORIGIN, -1.0).unwrap_err();
/// assert_eq!(err, GeometryError::Degenerate);
/// ```
#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum GeometryError {
    /// The shape has no area, such as a circle with a negative radius.
    Degenerate,
    /// A polygon was given fewer vertices than it needs.
    TooFewVertices {
        /// Number of vertices the operation needs.
        required: usize,
        /// Number of vertices that were supplied.
        found: usize,
    },
    /// A coordinate was infinite or not a number. Holds the bad value.
    NotFinite(f64),
    /// Text input could not be parsed.
    Parse(ParseError),
}

impl fmt::Display for GeometryError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            GeometryError::Degenerate => f.write_str("shape is degenerate"),
            GeometryError::TooFewVertices { required, found } => {
                write!(f, "expected at least {required} vertices, found {found}")
            }
            GeometryError::NotFinite(value) => write!(f, "coordinate {value} is not finite"),
            GeometryError::Parse(err) => write!(f, "parse error: {err}"),
        }
    }
}

impl Error for GeometryError {
    fn source(&self) -> Option<&(dyn Error + 'static)> {
        match self {
            GeometryError::Parse(err) => Some(err),
            _ => None,
        }
    }
}

impl From<ParseError> for GeometryError {
    fn from(err: ParseError) -> Self {
        GeometryError::Parse(err)
    }
}

/// The error returned when text does not describe a point or a shape.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ParseError {
    /// The text that failed to parse.
    pub input: String,
    /// Byte offset of the first character that was not understood.
    pub position: usize,
}

impl ParseError {
    /// Creates a parse error for `input` at byte offset `position`.
    pub fn new(input: impl Into<String>, position: usize) -> Self {
        ParseError {
            input: input.into(),
            position,
        }
    }
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "unexpected input at byte {} of {:?}", self.position, self.input)
    }
}

impl Error for ParseError {}
