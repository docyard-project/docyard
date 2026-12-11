"""A fixture package used to exercise extraction through the FFI."""


def add(left: int, right: int) -> int:
    """Add two integers.

    Longer description, so the summary/description split is exercised.
    """
    return left + right


class Widget:
    """A documented class."""

    def spin(self) -> None:
        """Spin the widget."""
