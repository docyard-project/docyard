"""A package that re-exports names from other modules."""

from ._impl import Hidden
from .core import LIMIT as LIMIT
from .core import Widget, make

__all__ = ["Widget", "make", "Hidden"]

not_exported = 1
"""Public by name, but left out of ``__all__``."""
