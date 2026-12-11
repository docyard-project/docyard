//! mylib-rs — Rust component of my project.

/// Add two integers.
///
/// # Examples
///
/// ```
/// assert_eq!(mylib_rs::add(2, 2), 4);
/// ```
pub fn add(a: i32, b: i32) -> i32 {
    a + b
}

/// Greet a person by name.
///
/// # Examples
///
/// ```
/// assert_eq!(mylib_rs::greet("world"), "Hello, world!");
/// ```
pub fn greet(name: &str) -> String {
    format!("Hello, {name}!")
}
