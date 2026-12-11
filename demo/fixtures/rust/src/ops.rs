//! Free functions over points and shapes.
//!
//! The functions cover the qualifiers a signature can carry (`const`,
//! `async`, `unsafe`, `extern "C"`), generics with inline bounds and
//! `where` clauses, explicit lifetimes, `impl Trait` in argument and
//! return position, and the conventional documentation sections
//! `# Examples`, `# Errors`, `# Panics`, and `# Safety`.

use crate::error::{GeometryError, ParseError, Result};
use crate::shapes::{Area, Point, Rect, Vector};
use crate::units::Scalar;

/// Returns the Euclidean distance between two points.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::distance;
/// use docyard_demo_rs::point;
///
/// assert_eq!(distance(&point!(0, 0), &point!(3, 4)), 5.0);
/// ```
pub fn distance(a: &Point, b: &Point) -> f64 {
    a.distance_to(b)
}

/// Returns the Euclidean distance between two points.
#[deprecated(since = "0.2.0", note = "use `distance` instead")]
pub fn dist(a: &Point, b: &Point) -> f64 {
    distance(a, b)
}

/// Returns `x` multiplied by itself. A `const fn`, usable in constants.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::square;
///
/// const AREA: f64 = square(1.5);
/// assert_eq!(AREA, 2.25);
/// ```
pub const fn square(x: f64) -> f64 {
    x * x
}

/// Interpolates linearly between two points.
///
/// `t = 0` gives `a` and `t = 1` gives `b`. Values outside that range
/// extrapolate along the same line.
#[must_use]
pub fn lerp(a: Point, b: Point, t: f64) -> Point {
    a + (b - a) * t
}

/// Clamps a value to the closed range from `low` to `high`.
///
/// A generic function with an inline trait bound.
///
/// # Panics
///
/// Panics if `low` is greater than `high`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::clamp_to;
///
/// assert_eq!(clamp_to(15, 0, 10), 10);
/// assert_eq!(clamp_to(-0.5, 0.0, 1.0), 0.0);
/// ```
pub fn clamp_to<T: Scalar>(value: T, low: T, high: T) -> T {
    assert!(low <= high, "low must not exceed high");
    if value < low {
        low
    } else if value > high {
        high
    } else {
        value
    }
}

/// Returns the mean position of a set of points, or `None` if the set is
/// empty.
///
/// A generic function with an explicit lifetime and a `where` clause. It
/// accepts anything that iterates over point references.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::centroid;
/// use docyard_demo_rs::{point, points};
///
/// let square = points![(0, 0), (2, 0), (2, 2), (0, 2)];
/// assert_eq!(centroid(&square), Some(point!(1, 1)));
/// assert_eq!(centroid(&[]), None);
/// ```
pub fn centroid<'a, I>(points: I) -> Option<Point>
where
    I: IntoIterator<Item = &'a Point>,
{
    let (mut sum, mut count) = (Vector(0.0, 0.0), 0usize);
    for point in points {
        sum = Vector(sum.0 + point.x, sum.1 + point.y);
        count += 1;
    }
    (count > 0).then(|| Point::ORIGIN + sum * (1.0 / count as f64))
}

/// Returns the smallest axis-aligned rectangle that contains every point.
///
/// # Errors
///
/// Returns [`GeometryError::TooFewVertices`] if `points` is empty, and
/// [`GeometryError::NotFinite`] if a coordinate is infinite or not a
/// number.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::bounding_box;
/// use docyard_demo_rs::points;
///
/// let bounds = bounding_box(&points![(1, 5), (4, 2), (3, 3)])?;
/// assert_eq!(bounds.size.width, 3.0);
/// assert_eq!(bounds.size.height, 3.0);
/// # Ok::<(), docyard_demo_rs::GeometryError>(())
/// ```
pub fn bounding_box(points: &[Point]) -> Result<Rect> {
    let first = points.first().ok_or(GeometryError::TooFewVertices {
        required: 1,
        found: 0,
    })?;
    let (mut low, mut high) = (*first, *first);
    for point in points {
        Point::try_new(point.x, point.y)?;
        low = Point::new(low.x.min(point.x), low.y.min(point.y));
        high = Point::new(high.x.max(point.x), high.y.max(point.y));
    }
    Ok(Rect::from_corners(low, high))
}

/// Returns the summed area of a mixed list of shapes.
///
/// Takes trait objects, so the shapes may have different types.
pub fn total_area(shapes: &[&dyn Area]) -> f64 {
    shapes.iter().map(|shape| shape.area()).sum()
}

/// Returns the shape with the largest area, or `None` if the slice is
/// empty.
///
/// The returned reference borrows from the slice.
pub fn largest<S>(shapes: &[S]) -> Option<&S>
where
    S: Area,
{
    shapes
        .iter()
        .max_by(|a, b| a.area().total_cmp(&b.area()))
}

/// Returns a lazy iterator over the points shifted by `offset`.
///
/// The return type is `impl Trait`, and the iterator borrows `points`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::translate_all;
/// use docyard_demo_rs::shapes::Vector;
/// use docyard_demo_rs::{point, points};
///
/// let moved: Vec<_> = translate_all(&points![(0, 0), (1, 1)], Vector(1.0, 0.0)).collect();
/// assert_eq!(moved, [point!(1, 0), point!(2, 1)]);
/// ```
pub fn translate_all<'a>(points: &'a [Point], offset: Vector) -> impl Iterator<Item = Point> + 'a {
    points.iter().map(move |point| *point + offset)
}

/// Sorts points in place by a caller-supplied key.
///
/// The key is a closure bound by `FnMut`, so it may keep state between
/// calls.
pub fn sort_by_key<F>(points: &mut [Point], mut key: F)
where
    F: FnMut(&Point) -> f64,
{
    points.sort_by(|a, b| key(a).total_cmp(&key(b)));
}

/// Parses points from text, one `(x, y)` pair per line.
///
/// An `async fn`. Blank lines are skipped. The function awaits nothing
/// itself, so it runs on any executor.
///
/// # Errors
///
/// Returns the [`ParseError`] of the first line that is not a point.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::load_points;
///
/// # fn block_on<F: std::future::Future>(future: F) -> F::Output {
/// #     let mut future = std::pin::pin!(future);
/// #     let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
/// #     loop {
/// #         if let std::task::Poll::Ready(out) = future.as_mut().poll(&mut cx) {
/// #             return out;
/// #         }
/// #     }
/// # }
/// let points = block_on(load_points("(0, 0)\n\n(3, 4)"))?;
/// assert_eq!(points.len(), 2);
/// # Ok::<(), docyard_demo_rs::error::ParseError>(())
/// ```
pub async fn load_points(text: impl AsRef<str>) -> Result<Vec<Point>, ParseError> {
    text.as_ref()
        .lines()
        .filter(|line| !line.trim().is_empty())
        .map(str::parse)
        .collect()
}

/// Views a raw pointer and a length as a slice of points.
///
/// # Safety
///
/// The caller must guarantee all of the following.
///
/// - `ptr` is non-null, aligned, and points to `len` initialized points.
/// - The memory is not mutated for the lifetime `'a`.
/// - `len * size_of::<Point>()` does not exceed `isize::MAX`.
///
/// # Examples
///
/// ```
/// use docyard_demo_rs::ops::points_from_raw;
/// use docyard_demo_rs::points;
///
/// let owned = points![(1, 2), (3, 4)];
/// // SAFETY: the pointer and length come from a live `Vec`.
/// let view = unsafe { points_from_raw(owned.as_ptr(), owned.len()) };
/// assert_eq!(view, owned.as_slice());
/// ```
pub unsafe fn points_from_raw<'a>(ptr: *const Point, len: usize) -> &'a [Point] {
    // SAFETY: upheld by the caller, see the function documentation.
    unsafe { std::slice::from_raw_parts(ptr, len) }
}

/// Returns the distance between `(ax, ay)` and `(bx, by)`.
///
/// An `extern "C"` function, callable from C with plain `double`
/// arguments.
pub extern "C" fn geo_distance(ax: f64, ay: f64, bx: f64, by: f64) -> f64 {
    distance(&Point::new(ax, ay), &Point::new(bx, by))
}
