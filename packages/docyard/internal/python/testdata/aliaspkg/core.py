"""Public definitions."""

LIMIT = 3
"""A constant that the package imports but does not export."""


class Widget:
    """A widget, defined here and re-exported by the package."""

    def spin(self) -> None:
        """Turn the widget."""


def make() -> Widget:
    """Create a widget."""
    return Widget()
