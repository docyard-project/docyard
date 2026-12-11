"""Job records, their states, and the value types that describe them.

This module collects the plain data types of the package: enumerations,
a frozen generic dataclass, a named tuple, a typed dictionary, module
constants, type variables, and type aliases in both the assignment form
and the ``type`` statement form.
"""

import enum
import time
import uuid
from collections.abc import Callable, Mapping
from dataclasses import dataclass, field, replace
from typing import Any, Final, Generic, NamedTuple, NotRequired, Self, TypeAlias, TypedDict, TypeVar

T = TypeVar("T")
"""Type of the value a job handler returns."""

MAX_ATTEMPTS: Final[int] = 5
"""Default number of times a job runs before it is marked as failed."""

DEFAULT_TIMEOUT: float = 30.0
"""Default time limit for one attempt, in seconds."""

default_tags: tuple[str, ...] = ()
"""Tags attached to a job when the caller supplies none."""

Payload: TypeAlias = Mapping[str, Any]
"""Arguments passed to a job handler, keyed by parameter name."""

type HandlerFn[R] = Callable[[Payload], R]
"""A callable that executes a job payload and returns its result."""


class Priority(enum.IntEnum):
    """Scheduling priority of a job.

    Higher values are dequeued first. Members compare as integers.

    Examples
    --------
    >>> Priority.HIGH > Priority.NORMAL
    True
    >>> Priority(10)
    <Priority.NORMAL: 10>
    """

    LOW = 0
    """Runs only when nothing else is waiting."""

    NORMAL = 10
    """The default priority."""

    HIGH = 20
    """Runs before every job of normal priority."""

    @property
    def is_urgent(self) -> bool:
        """Whether jobs of this priority skip the rate limiter."""
        return self >= Priority.HIGH


class JobState(enum.Enum):
    """Lifecycle state of a job."""

    PENDING = "pending"
    """Waiting in the queue."""

    RUNNING = "running"
    """Claimed by a worker."""

    SUCCEEDED = "succeeded"
    """Finished without raising."""

    FAILED = "failed"
    """Raised on its last permitted attempt."""

    CANCELLED = "cancelled"
    """Removed before a worker claimed it."""

    @property
    def is_terminal(self) -> bool:
        """Whether a job in this state will never run again."""
        return self in (JobState.SUCCEEDED, JobState.FAILED, JobState.CANCELLED)

    @classmethod
    def parse(cls, text: str) -> Self:
        """Look up a state by its lowercase name.

        Parameters
        ----------
        text : str
            A state name such as ``"pending"``. Case and surrounding
            whitespace are ignored.

        Returns
        -------
        JobState
            The matching member.

        Raises
        ------
        ValueError
            If ``text`` does not name a state.
        """
        return cls(text.strip().lower())


class JobOptions(TypedDict):
    """Optional settings accepted when a job is enqueued.

    Every key may be omitted.
    """

    priority: NotRequired[Priority]
    """Scheduling priority."""

    timeout: NotRequired[float]
    """Time limit for one attempt, in seconds."""

    tags: NotRequired[tuple[str, ...]]
    """Free-form labels used for filtering."""


class JobResult(NamedTuple):
    """Outcome of one finished job."""

    job_id: str
    """Identifier of the job."""

    state: JobState
    """Terminal state the job reached."""

    value: object = None
    """Return value of the handler, or ``None`` if the job failed."""

    duration: float = 0.0
    """Wall-clock run time of the final attempt, in seconds."""

    @property
    def ok(self) -> bool:
        """Whether the job succeeded."""
        return self.state is JobState.SUCCEEDED


@dataclass(frozen=True, slots=True)
class Job(Generic[T]):
    """An immutable record of one unit of work.

    A job is generic in ``T``, the type its handler returns. Instances are
    frozen, so every state change produces a new record.

    Parameters
    ----------
    name : str
        Name of the handler that runs the job.
    payload : Payload
        Arguments passed to the handler.
    priority : Priority, optional
        Scheduling priority.
    timeout : float, optional
        Time limit for one attempt, in seconds.
    tags : tuple of str, optional
        Free-form labels used for filtering.

    See Also
    --------
    JobResult : The record produced when a job finishes.
    docyard_demo_py.queue.JobQueue.enqueue : The usual way to create jobs.

    Notes
    -----
    Two jobs compare equal only when all fields match, including the
    generated identifier, so freshly created jobs are never equal.

    Examples
    --------
    >>> job = Job("resize", {"width": 640})
    >>> job.state
    <JobState.PENDING: 'pending'>
    >>> job.with_state(JobState.RUNNING).attempts
    1
    """

    name: str
    """Name of the handler that runs the job."""

    payload: Payload = field(default_factory=dict)
    """Arguments passed to the handler."""

    priority: Priority = Priority.NORMAL
    """Scheduling priority."""

    timeout: float = DEFAULT_TIMEOUT
    """Time limit for one attempt, in seconds."""

    tags: tuple[str, ...] = default_tags
    """Free-form labels used for filtering."""

    id: str = field(default_factory=lambda: Job.new_id(), compare=True)
    """Unique identifier, generated when the job is created."""

    state: JobState = JobState.PENDING
    """Current lifecycle state."""

    attempts: int = 0
    """Number of times a worker has started the job."""

    created_at: float = field(default_factory=time.time, repr=False)
    """Creation time as seconds since the epoch."""

    @staticmethod
    def new_id() -> str:
        """Generate a fresh job identifier.

        Returns
        -------
        str
            A 32-character hexadecimal string.
        """
        return uuid.uuid4().hex

    @classmethod
    def from_options(cls, name: str, payload: Payload, options: JobOptions) -> Self:
        """Build a job from a name, a payload, and a dictionary of options.

        Parameters
        ----------
        name : str
            Name of the handler that runs the job.
        payload : Payload
            Arguments passed to the handler.
        options : JobOptions
            Optional settings. Missing keys fall back to the field defaults.

        Returns
        -------
        Job
            A new pending job.
        """
        return cls(name, payload, **options)

    @property
    def is_retryable(self) -> bool:
        """Whether the job may be attempted again after a failure."""
        return not self.state.is_terminal and self.attempts < MAX_ATTEMPTS

    def with_state(self, state: JobState) -> Self:
        """Return a copy of the job in a new state.

        Moving to :attr:`JobState.RUNNING` also increments
        :attr:`attempts`.

        Parameters
        ----------
        state : JobState
            The state of the returned copy.

        Returns
        -------
        Job
            The updated copy. The original is unchanged.
        """
        attempts = self.attempts + (1 if state is JobState.RUNNING else 0)
        return replace(self, state=state, attempts=attempts)
