"""Exceptions raised by the job queue.

All exceptions derive from :class:`QueueError`, so callers can catch the
whole family with one ``except`` clause.
"""


class QueueError(Exception):
    """Base class for every error this package raises."""


class QueueFullError(QueueError):
    """Raised when a bounded queue cannot accept another job.

    Parameters
    ----------
    capacity : int
        Maximum number of jobs the queue holds.

    Attributes
    ----------
    capacity : int
        Maximum number of jobs the queue holds.
    """

    def __init__(self, capacity: int) -> None:
        super().__init__(f"queue is full ({capacity} jobs)")
        self.capacity = capacity
        """Maximum number of jobs the queue holds."""


class JobNotFoundError(QueueError, KeyError):
    """Raised when a job identifier does not match any stored job.

    The class also derives from :class:`KeyError`, so code that treats the
    queue as a mapping keeps working.
    """


class JobTimeoutError(QueueError, TimeoutError):
    """Raised when a job runs longer than its timeout.

    Parameters
    ----------
    job_id : str
        Identifier of the job that timed out.
    timeout : float
        The limit that was exceeded, in seconds.
    """

    def __init__(self, job_id: str, timeout: float) -> None:
        super().__init__(f"job {job_id} exceeded {timeout:g} s")
        self.job_id = job_id
        """Identifier of the job that timed out."""
        self.timeout = timeout
        """The limit that was exceeded, in seconds."""
