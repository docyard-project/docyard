/// Bounds for the functions of this crate.
///
/// Defined in a private module and re-exported from the crate root.
#[derive(Debug, Clone, Copy)]
pub struct Limits {
    /// The smallest accepted value.
    pub min: u32,
    /// The largest accepted value.
    pub max: u32,
}

impl Limits {
    /// Reports whether a value is within the limits.
    pub fn contains(&self, value: u32) -> bool {
        (self.min..=self.max).contains(&value)
    }
}
