//! mylib — example Rust library.

/// Add two integers.
///
/// # Examples
///
/// ```
/// assert_eq!(mylib::add(2, 2), 4);
/// ```
pub fn add(a: i32, b: i32) -> i32 {
    a + b
}

/// Greet a person by name.
///
/// # Examples
///
/// ```
/// assert_eq!(mylib::greet("world"), "Hello, world!");
/// ```
pub fn greet(name: &str) -> String {
    format!("Hello, {name}!")
}
