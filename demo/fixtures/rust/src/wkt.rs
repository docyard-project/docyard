//! Reading and writing the well-known text (WKT) format.
//!
//! This module is compiled only when the `wkt` feature is enabled. The
//! feature is part of the default set, so the module is present in the
//! generated documentation.

use crate::error::ParseError;
use crate::shapes::{Point, Shape};

/// Formats a shape as well-known text.
///
/// Circles have no WKT representation and are written as their center
/// point. The empty shape is written as `GEOMETRYCOLLECTION EMPTY`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::point;
/// use docyard_demo_rs::shapes::Shape;
/// use docyard_demo_rs::wkt::to_wkt;
///
/// let segment = Shape::Segment(point!(0, 0), point!(1, 2));
/// assert_eq!(to_wkt(&segment), "LINESTRING (0 0, 1 2)");
/// ```
pub fn to_wkt(shape: &Shape) -> String {
    match shape {
        Shape::Empty => "GEOMETRYCOLLECTION EMPTY".to_string(),
        Shape::Circle(circle) => format!("POINT ({} {})", circle.center.x, circle.center.y),
        Shape::Segment(a, b) => format!("LINESTRING ({} {}, {} {})", a.x, a.y, b.x, b.y),
        Shape::Rect { origin, size } => {
            let (x0, y0) = (origin.x, origin.y);
            let (x1, y1) = (x0 + size.width, y0 + size.height);
            format!("POLYGON (({x0} {y0}, {x1} {y0}, {x1} {y1}, {x0} {y1}, {x0} {y0}))")
        }
    }
}

/// Parses a WKT point such as `POINT (1 2)`.
///
/// # Errors
///
/// Returns a [`ParseError`] if the text is not a WKT point.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::point;
/// use docyard_demo_rs::wkt::parse_point;
///
/// assert_eq!(parse_point("POINT (1 2)"), Ok(point!(1, 2)));
/// assert!(parse_point("LINESTRING (0 0, 1 1)").is_err());
/// ```
pub fn parse_point(text: &str) -> Result<Point, ParseError> {
    let fail = |position| ParseError::new(text, position);
    let body = text
        .trim()
        .strip_prefix("POINT")
        .ok_or_else(|| fail(0))?
        .trim()
        .strip_prefix('(')
        .and_then(|rest| rest.strip_suffix(')'))
        .ok_or_else(|| fail(5))?;
    let mut parts = body.split_whitespace().map(str::parse::<f64>);
    match (parts.next(), parts.next(), parts.next()) {
        (Some(Ok(x)), Some(Ok(y)), None) => Ok(Point::new(x, y)),
        _ => Err(fail(text.find('(').map_or(0, |at| at + 1))),
    }
}
