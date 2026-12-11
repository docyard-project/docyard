"""A second public module that exports the private class."""

from ._impl import Hidden

__all__ = ["Hidden", "call"]


def call() -> Hidden:
    """Return a hidden object."""
    return Hidden()
