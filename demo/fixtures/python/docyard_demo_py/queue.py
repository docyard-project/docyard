"""The job queue itself.

:class:`JobQueue` is a generic class written with the type parameter
syntax (``class JobQueue[T]``). It shows the member kinds a class page
needs to cover: a documented constructor, class and instance attributes,
properties with setters, class and static methods, overloads, generators,
context manager methods, and a nested class.
"""

from collections.abc import Iterable, Iterator
from dataclasses import dataclass
from types import TracebackType
from typing import ClassVar, Literal, Self, overload

from .errors import JobNotFoundError, QueueFullError
from .jobs import Job, JobOptions, JobState, Payload, Priority
from .protocols import Backend, MemoryBackend

UNBOUNDED: int = 0
"""Capacity value meaning that a queue accepts any number of jobs."""


class JobQueue[T]:
    """A priority queue of jobs whose handlers return ``T``.

    Jobs are dequeued by descending priority and, within one priority, in
    the order they were enqueued. The queue is a context manager: leaving
    the ``with`` block closes it.

    Parameters
    ----------
    name : str, optional
        Name used in log messages and metrics.
    capacity : int, optional
        Maximum number of pending jobs. :data:`UNBOUNDED` disables the
        limit.
    backend : Backend, optional
        Storage for pending jobs. A fresh
        :class:`~docyard_demo_py.protocols.MemoryBackend` is created when
        omitted.

    Raises
    ------
    ValueError
        If ``capacity`` is negative.

    See Also
    --------
    docyard_demo_py.workers.pool.WorkerPool : Runs the jobs of a queue.

    Notes
    -----
    The queue is not safe to share between threads. Use one queue per
    thread, or guard it with a lock.

    Examples
    --------
    Enqueue two jobs and take them out in priority order.

    >>> queue = JobQueue("thumbnails", capacity=100)
    >>> _ = queue.enqueue("resize", {"width": 640})
    >>> _ = queue.enqueue("purge", priority=Priority.HIGH)
    >>> queue.dequeue().name
    'purge'

    Use the queue as a context manager to close it automatically.

    >>> with JobQueue() as queue:
    ...     _ = queue.enqueue("noop")
    >>> queue.closed
    True
    """

    default_capacity: ClassVar[int] = UNBOUNDED
    """Capacity used by :meth:`from_names` for every queue it creates."""

    @dataclass(frozen=True)
    class Stats:
        """A snapshot of queue counters.

        Instances are returned by :meth:`JobQueue.stats`.
        """

        pending: int
        """Jobs waiting to run."""

        enqueued: int
        """Jobs accepted since the queue was created."""

        dequeued: int
        """Jobs handed to workers since the queue was created."""

        @property
        def in_flight(self) -> int:
            """Jobs handed out and not yet pending again."""
            return self.enqueued - self.dequeued - self.pending

    def __init__(
        self,
        name: str = "default",
        *,
        capacity: int = UNBOUNDED,
        backend: Backend | None = None,
    ) -> None:
        if capacity < 0:
            raise ValueError("capacity must not be negative")
        self.name = name
        """Name used in log messages and metrics."""
        self.closed = False
        """Whether the queue has stopped accepting jobs."""
        self._capacity = capacity
        self._backend = backend if backend is not None else MemoryBackend()
        self._jobs: dict[str, Job[T]] = {}
        self._enqueued = 0
        self._dequeued = 0

    def __len__(self) -> int:
        return self._backend.size

    def __iter__(self) -> Iterator[Job[T]]:
        """Iterate over known jobs in the order they were enqueued.

        Yields
        ------
        Job
            Each job the queue still tracks, pending or not.
        """
        return iter(list(self._jobs.values()))

    def __enter__(self) -> Self:
        """Enter the runtime context.

        Returns
        -------
        JobQueue
            The queue itself.
        """
        return self

    def __exit__(
        self,
        exc_type: type[BaseException] | None,
        exc: BaseException | None,
        traceback: TracebackType | None,
    ) -> Literal[False]:
        """Close the queue and let any exception propagate.

        Parameters
        ----------
        exc_type : type of BaseException or None
            Class of the exception raised in the block, if any.
        exc : BaseException or None
            The exception instance, if any.
        traceback : TracebackType or None
            Traceback of the exception, if any.

        Returns
        -------
        bool
            Always ``False``, so exceptions are never suppressed.
        """
        self.close()
        return False

    @property
    def capacity(self) -> int:
        """Maximum number of pending jobs.

        Assigning a new value changes the limit for later calls to
        :meth:`enqueue`. Jobs already pending are kept even if they
        exceed the new limit.

        Raises
        ------
        ValueError
            On assignment, if the new capacity is negative.
        """
        return self._capacity

    @capacity.setter
    def capacity(self, value: int) -> None:
        if value < 0:
            raise ValueError("capacity must not be negative")
        self._capacity = value

    @property
    def is_full(self) -> bool:
        """Whether :meth:`enqueue` would raise :class:`QueueFullError`."""
        return self._capacity != UNBOUNDED and len(self) >= self._capacity

    @classmethod
    def from_names(cls, names: Iterable[str]) -> dict[str, Self]:
        """Create one queue per name.

        Parameters
        ----------
        names : iterable of str
            Queue names. Duplicates collapse into one queue.

        Returns
        -------
        dict of str to JobQueue
            The new queues keyed by name, each with
            :attr:`default_capacity`.
        """
        return {name: cls(name, capacity=cls.default_capacity) for name in names}

    @staticmethod
    def validate_name(name: str) -> str:
        """Normalize a queue name and check that it is usable.

        Parameters
        ----------
        name : str
            Candidate name.

        Returns
        -------
        str
            The name in lowercase with surrounding whitespace removed.

        Raises
        ------
        ValueError
            If the normalized name is empty or contains whitespace.
        """
        cleaned = name.strip().lower()
        if not cleaned or any(ch.isspace() for ch in cleaned):
            raise ValueError(f"invalid queue name: {name!r}")
        return cleaned

    def enqueue(
        self,
        name: str,
        payload: Payload | None = None,
        /,
        *,
        priority: Priority = Priority.NORMAL,
        timeout: float | None = None,
        tags: Iterable[str] = (),
    ) -> Job[T]:
        """Add a job to the queue.

        ``name`` and ``payload`` are positional-only; every other
        parameter is keyword-only.

        Parameters
        ----------
        name : str
            Name of the handler that runs the job.
        payload : Payload, optional
            Arguments passed to the handler. Defaults to an empty mapping.
        priority : Priority, optional
            Scheduling priority.
        timeout : float, optional
            Time limit for one attempt, in seconds. ``None`` selects
            :data:`~docyard_demo_py.jobs.DEFAULT_TIMEOUT`.
        tags : iterable of str, optional
            Free-form labels used for filtering.

        Returns
        -------
        Job
            The stored job in state :attr:`JobState.PENDING`.

        Raises
        ------
        QueueFullError
            If the queue is at capacity.
        RuntimeError
            If the queue is closed.

        Examples
        --------
        >>> queue = JobQueue()
        >>> job = queue.enqueue("report", {"month": 3}, tags=["finance"])
        >>> job.tags
        ('finance',)
        """
        if self.closed:
            raise RuntimeError("queue is closed")
        if self.is_full:
            raise QueueFullError(self._capacity)
        options: JobOptions = {"priority": priority, "tags": tuple(tags)}
        if timeout is not None:
            options["timeout"] = timeout
        job: Job[T] = Job.from_options(name, payload or {}, options)
        self._backend.push(job)
        self._jobs[job.id] = job
        self._enqueued += 1
        return job

    def enqueue_many(self, *names: str, **options: object) -> list[Job[T]]:
        """Add several jobs that share the same options.

        Parameters
        ----------
        *names : str
            Handler names, one job per name.
        **options : object
            Keyword arguments forwarded to :meth:`enqueue` for every job.

        Returns
        -------
        list of Job
            The stored jobs in the order of ``names``.
        """
        return [self.enqueue(name, **options) for name in names]  # type: ignore[arg-type]

    def dequeue(self) -> Job[T]:
        """Remove the next job and mark it as running.

        Returns
        -------
        Job
            The job in state :attr:`JobState.RUNNING`.

        Raises
        ------
        JobNotFoundError
            If no job is pending.
        """
        job = self._backend.pop().with_state(JobState.RUNNING)
        self._jobs[job.id] = job
        self._dequeued += 1
        return job

    @overload
    def get(self, job_id: str) -> Job[T]: ...

    @overload
    def get(self, job_id: str, default: Job[T] | None) -> Job[T] | None: ...

    def get(self, job_id: str, *default: Job[T] | None) -> Job[T] | None:
        """Look up a job by identifier.

        The method has two overloads. With one argument it raises for
        unknown identifiers; with a ``default`` it returns that instead.

        Parameters
        ----------
        job_id : str
            Identifier returned by :meth:`enqueue`.
        *default : Job or None
            At most one fallback value for unknown identifiers.

        Returns
        -------
        Job or None
            The job, or the fallback.

        Raises
        ------
        JobNotFoundError
            If the identifier is unknown and no fallback was given.
        """
        try:
            return self._jobs[job_id]
        except KeyError:
            if default:
                return default[0]
            raise JobNotFoundError(job_id) from None

    def drain(self, limit: int | None = None) -> Iterator[Job[T]]:
        """Dequeue jobs lazily until the queue is empty.

        This is a generator method. Jobs are removed one at a time as the
        caller advances the iterator.

        Parameters
        ----------
        limit : int, optional
            Stop after this many jobs. ``None`` drains everything.

        Yields
        ------
        Job
            The next job in priority order, in state
            :attr:`JobState.RUNNING`.
        """
        taken = 0
        while len(self) and (limit is None or taken < limit):
            yield self.dequeue()
            taken += 1

    def stats(self) -> "JobQueue.Stats":
        """Take a snapshot of the queue counters.

        Returns
        -------
        JobQueue.Stats
            Counters at the time of the call.
        """
        return JobQueue.Stats(len(self), self._enqueued, self._dequeued)

    def close(self) -> None:
        """Stop accepting jobs.

        Pending jobs stay available to :meth:`dequeue`. Calling the method
        again has no effect.
        """
        self.closed = True

    def _forget(self, job_id: str) -> None:
        """Drop a finished job. Private, so it is not documented."""
        self._jobs.pop(job_id, None)
