"""Extension points: structural protocols and abstract base classes.

A :class:`Handler` is anything callable with a payload. A :class:`Backend`
stores pending jobs, and :class:`MemoryBackend` is the implementation the
queue uses by default.
"""

import abc
import heapq
import itertools
from typing import Protocol, TypeVar, runtime_checkable

from .errors import JobNotFoundError
from .jobs import Job, Payload

R_co = TypeVar("R_co", covariant=True)
"""Covariant result type of a :class:`Handler`."""


@runtime_checkable
class Handler(Protocol[R_co]):
    """Structural type of a job handler.

    Any callable that accepts a payload satisfies this protocol; no
    subclassing is required. The protocol is runtime checkable, so
    ``isinstance(obj, Handler)`` works.

    Examples
    --------
    >>> def send_email(payload):
    ...     return len(payload)
    >>> isinstance(send_email, Handler)
    True
    """

    def __call__(self, payload: Payload) -> R_co:
        """Run the job.

        Parameters
        ----------
        payload : Payload
            Arguments of the job.

        Returns
        -------
        R_co
            The job result.
        """
        ...


class SupportsClose(Protocol):
    """Structural type of a resource that can be closed."""

    def close(self) -> None:
        """Release the resource."""
        ...


class Backend(abc.ABC):
    """Abstract storage for pending jobs.

    Subclasses implement :meth:`push`, :meth:`pop`, and :attr:`size`.
    The remaining methods are built on those three.
    """

    @abc.abstractmethod
    def push(self, job: Job) -> None:
        """Store a job.

        Parameters
        ----------
        job : Job
            The job to store.
        """

    @abc.abstractmethod
    def pop(self) -> Job:
        """Remove and return the job that should run next.

        Returns
        -------
        Job
            The job with the highest priority. Among equal priorities,
            the job stored first.

        Raises
        ------
        JobNotFoundError
            If the backend is empty.
        """

    @property
    @abc.abstractmethod
    def size(self) -> int:
        """Number of stored jobs."""

    def is_empty(self) -> bool:
        """Report whether the backend holds no jobs.

        Returns
        -------
        bool
            ``True`` when :attr:`size` is zero.
        """
        return self.size == 0

    def clear(self) -> int:
        """Remove every stored job.

        Returns
        -------
        int
            Number of jobs removed.
        """
        removed = 0
        while not self.is_empty():
            self.pop()
            removed += 1
        return removed


class MemoryBackend(Backend):
    """A :class:`Backend` that keeps jobs in a binary heap in memory."""

    def __init__(self) -> None:
        self._heap: list[tuple[int, int, Job]] = []
        self._counter = itertools.count()

    def push(self, job: Job) -> None:
        """Store a job in the heap.

        Parameters
        ----------
        job : Job
            The job to store.
        """
        heapq.heappush(self._heap, (-int(job.priority), next(self._counter), job))

    def pop(self) -> Job:
        """Remove and return the job that should run next.

        Returns
        -------
        Job
            The job with the highest priority.

        Raises
        ------
        JobNotFoundError
            If the backend is empty.
        """
        if not self._heap:
            raise JobNotFoundError("backend is empty")
        return heapq.heappop(self._heap)[2]

    @property
    def size(self) -> int:
        """Number of stored jobs."""
        return len(self._heap)
