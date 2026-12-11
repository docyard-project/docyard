"""Scheduling helpers with Google-style docstrings.

Every docstring in this module uses the Google layout (``Args:``,
``Returns:``, ``Raises:``, ``Yields:``, ``Example:``) where the rest of
the package uses the NumPy layout. The module also covers decorated
functions, a deprecated function, overloads, single dispatch, generators,
and context managers.
"""

import functools
import re
import warnings
from collections.abc import Callable, Iterable, Iterator
from contextlib import contextmanager
from typing import ParamSpec, TypeVar, overload

from ..jobs import Job, Priority
from ..queue import JobQueue

P = ParamSpec("P")
"""Parameters of a function wrapped by :func:`traced`."""

R = TypeVar("R")
"""Return type of a function wrapped by :func:`traced`."""

INTERVAL_UNITS: dict[str, float] = {"s": 1.0, "m": 60.0, "h": 3600.0, "d": 86400.0}
"""Seconds per unit suffix accepted by :func:`parse_interval`."""

trace_log: list[str] = []
"""Names of the traced functions that have been called, oldest first."""


def traced(func: Callable[P, R]) -> Callable[P, R]:
    """Record every call of the decorated function in the trace log.

    Args:
        func: The function to wrap.

    Returns:
        A wrapper with the same signature that appends the function name
        to ``trace_log`` before delegating.
    """

    @functools.wraps(func)
    def wrapper(*args: P.args, **kwargs: P.kwargs) -> R:
        trace_log.append(func.__name__)
        return func(*args, **kwargs)

    return wrapper


@functools.lru_cache(maxsize=128)
def parse_interval(text: str) -> float:
    """Convert a duration such as ``"90s"`` or ``"1.5h"`` to seconds.

    Results are cached, so repeated calls with the same text are free.

    Args:
        text: A number followed by one unit suffix from
            ``INTERVAL_UNITS``.

    Returns:
        The duration in seconds.

    Raises:
        ValueError: If the text is not a number followed by a known unit.

    Example:
        >>> parse_interval("2m")
        120.0
    """
    match = re.fullmatch(r"\s*(\d+(?:\.\d+)?)\s*([smhd])\s*", text)
    if match is None:
        raise ValueError(f"invalid interval: {text!r}")
    return float(match[1]) * INTERVAL_UNITS[match[2]]


@traced
def schedule(
    queue: JobQueue,
    name: str,
    /,
    *tags: str,
    delay: float | str = 0.0,
    priority: Priority = Priority.NORMAL,
    **payload: object,
) -> Job:
    """Enqueue a job that should not start before a delay has passed.

    The delay is stored in the payload under the key ``"_delay"``; workers
    are expected to honor it.

    Args:
        queue: The queue that receives the job. Positional-only.
        name: Name of the handler that runs the job. Positional-only.
        *tags: Labels attached to the job.
        delay: Seconds to wait, or text accepted by ``parse_interval``.
            Keyword-only.
        priority: Scheduling priority. Keyword-only.
        **payload: Arguments passed to the handler.

    Returns:
        The stored job.

    Raises:
        ValueError: If ``delay`` is negative or cannot be parsed.
        QueueFullError: If the queue is at capacity.
    """
    seconds = parse_interval(delay) if isinstance(delay, str) else float(delay)
    if seconds < 0:
        raise ValueError("delay must not be negative")
    return queue.enqueue(name, {**payload, "_delay": seconds}, priority=priority, tags=tags)


@warnings.deprecated("Use schedule() with the delay keyword instead.")
def schedule_later(queue: JobQueue, name: str, seconds: float) -> Job:
    """Enqueue a job with a delay given in seconds.

    .. deprecated:: 0.2.0
        Use :func:`schedule` with the ``delay`` keyword instead.

    Args:
        queue: The queue that receives the job.
        name: Name of the handler that runs the job.
        seconds: Seconds to wait before the job may start.

    Returns:
        The stored job.
    """
    return schedule(queue, name, delay=seconds)


def batched(jobs: Iterable[Job], size: int) -> Iterator[list[Job]]:
    """Group jobs into lists of at most ``size`` items.

    This is a generator function. The last batch may be shorter.

    Args:
        jobs: The jobs to group.
        size: Maximum number of jobs per batch.

    Yields:
        The next batch, in input order.

    Raises:
        ValueError: If ``size`` is less than one.
    """
    if size < 1:
        raise ValueError("size must be at least 1")
    batch: list[Job] = []
    for job in jobs:
        batch.append(job)
        if len(batch) == size:
            yield batch
            batch = []
    if batch:
        yield batch


@overload
def coerce_priority(value: Priority) -> Priority: ...
@overload
def coerce_priority(value: int) -> Priority: ...
@overload
def coerce_priority(value: str) -> Priority: ...
def coerce_priority(value: Priority | int | str) -> Priority:
    """Convert a priority given as a member, a number, or a name.

    The function has one overload per accepted input type.

    Args:
        value: A ``Priority`` member, its integer value, or its name in
            any letter case.

    Returns:
        The matching ``Priority`` member.

    Raises:
        ValueError: If a number does not match any member.
        KeyError: If a name does not match any member.
    """
    if isinstance(value, str):
        return Priority[value.strip().upper()]
    return Priority(value)


@functools.singledispatch
def describe(item: object) -> str:
    """Render a short human-readable description of a scheduling object.

    The function dispatches on the type of ``item``. Implementations are
    registered for jobs and queues; other objects fall back to ``repr``.

    Args:
        item: The object to describe.

    Returns:
        A one-line description.
    """
    return repr(item)


@describe.register
def _describe_job(item: Job) -> str:
    return f"job {item.name} [{item.state.value}]"


@describe.register
def _describe_queue(item: JobQueue) -> str:
    return f"queue {item.name} ({len(item)} pending)"


@contextmanager
def paused(queue: JobQueue) -> Iterator[JobQueue]:
    """Temporarily stop a queue from accepting jobs.

    Use the function in a ``with`` statement. The queue is closed inside
    the block and reopened afterwards, also when the block raises.

    Args:
        queue: The queue to pause.

    Yields:
        The same queue, closed for the duration of the block.
    """
    was_closed = queue.closed
    queue.closed = True
    try:
        yield queue
    finally:
        queue.closed = was_closed
