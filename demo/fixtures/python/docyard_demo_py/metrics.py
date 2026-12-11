"""Counters and timing statistics for a running queue.

The module keeps a small in-process registry of named counters and a
dataclass that summarizes how long jobs took.

The sections below show the module-level docstring sections that the
NumPy convention allows.

Attributes
----------
REGISTRY : dict[str, int]
    Current value of every counter, keyed by name.
DEFAULT_BUCKETS : tuple[float, ...]
    Upper bounds, in seconds, of the histogram buckets.

Notes
-----
Counters are plain integers and are not synchronized. Updating one from
several threads can lose increments; guard calls with a lock if that
matters.

See Also
--------
docyard_demo_py.queue.JobQueue : The queue these metrics describe.
docyard_demo_py.workers.pool.WorkerPool : Reports a counter per worker.

Yields
------
tuple[str, int]
    Reading the module's :func:`iter_counters` generator yields one
    ``(name, value)`` pair per counter. The section is repeated here only
    to document it at module level.

Warns
-----
RuntimeWarning
    Emitted by :func:`record` when a counter name is used for the first
    time without having been declared with :func:`declare`.

Examples
--------
>>> declare("emails.sent")
>>> record("emails.sent")
>>> REGISTRY["emails.sent"]
1
"""

import statistics
import warnings
from collections.abc import Iterator, Sequence
from dataclasses import dataclass, field
from functools import cached_property
from typing import Final

REGISTRY: dict[str, int] = {}
"""Current value of every counter, keyed by name."""

DEFAULT_BUCKETS: Final[tuple[float, ...]] = (0.01, 0.1, 1.0, 10.0)
"""Upper bounds, in seconds, of the histogram buckets."""


def declare(name: str) -> None:
    """Create a counter with the value zero.

    Parameters
    ----------
    name : str
        Name of the counter, such as ``"emails.sent"``.
    """
    REGISTRY.setdefault(name, 0)


def record(name: str, amount: int = 1) -> int:
    """Add to a counter and return its new value.

    Parameters
    ----------
    name : str
        Name of the counter.
    amount : int, default 1
        Number to add. May be negative.

    Returns
    -------
    int
        The counter value after the update.

    Warns
    -----
    RuntimeWarning
        If the counter was never declared. It is created on the fly.
    """
    if name not in REGISTRY:
        warnings.warn(f"counter {name!r} was not declared", RuntimeWarning, stacklevel=2)
        REGISTRY[name] = 0
    REGISTRY[name] += amount
    return REGISTRY[name]


def iter_counters() -> Iterator[tuple[str, int]]:
    """Iterate over all counters in name order.

    Yields
    ------
    tuple[str, int]
        A counter name and its current value.
    """
    for name in sorted(REGISTRY):
        yield name, REGISTRY[name]


@dataclass
class Timings:
    """Summary statistics over a list of run times.

    Parameters
    ----------
    samples : list[float]
        Run times in seconds, in the order the jobs finished.
    buckets : tuple[float, ...], optional
        Histogram bucket bounds in seconds.

    Attributes
    ----------
    count : int
        Number of samples. Computed from ``samples``; not an init argument.
    counts : list[int]
        Samples per bucket. Created empty for every instance.
    """

    samples: list[float] = field(default_factory=list)
    buckets: tuple[float, ...] = DEFAULT_BUCKETS
    count: int = field(init=False)
    counts: list[int] = field(default_factory=list, repr=False)

    def __post_init__(self) -> None:
        self.count = len(self.samples)
        self.counts = [
            sum(1 for s in self.samples if s <= bound) for bound in self.buckets
        ]

    @cached_property
    def mean(self) -> float:
        """Arithmetic mean of the samples, or ``0.0`` when there are none."""
        return statistics.fmean(self.samples) if self.samples else 0.0

    def percentile(self, q: float) -> float:
        """Return the ``q``-th percentile of the samples.

        Parameters
        ----------
        q : float
            Percentile between 0 and 100.

        Returns
        -------
        float
            The interpolated value, or ``0.0`` for an empty sample list.

        Raises
        ------
        ValueError
            If ``q`` is outside the range 0 to 100.
        """
        if not 0 <= q <= 100:
            raise ValueError("q must be between 0 and 100")
        if not self.samples:
            return 0.0
        ordered = sorted(self.samples)
        index = (len(ordered) - 1) * q / 100
        low = int(index)
        high = min(low + 1, len(ordered) - 1)
        return ordered[low] + (ordered[high] - ordered[low]) * (index - low)

    @classmethod
    def merge(cls, parts: Sequence["Timings"]) -> "Timings":
        """Combine several summaries into one.

        Parameters
        ----------
        parts : sequence of Timings
            The summaries to combine.

        Returns
        -------
        Timings
            A summary over all samples of all parts.
        """
        return cls(samples=[s for part in parts for s in part.samples])
