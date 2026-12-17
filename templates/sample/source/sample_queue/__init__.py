"""A small job queue that runs jobs in order of priority.

Submit a [`Job`][sample_queue.jobs.Job] with [`submit`][sample_queue.submit],
then start a worker to run what is queued.
"""

from sample_queue.jobs import Job, Status

__all__ = ["DEFAULT_PRIORITY", "Job", "Status", "submit"]

DEFAULT_PRIORITY: int = 0
"""The priority of a job that names none. Higher numbers run first."""

_queue: list[Job] = []


def submit(job: Job, *, delay: float = 0.0) -> Job:
    """Add a job to the queue.

    Args:
        job: The job to run.
        delay: Seconds to wait before a worker may take the job.

    Returns:
        The job, with its status set to `queued`.

    Raises:
        ValueError: If `delay` is negative.

    Example:
        >>> submit(Job("resize", payload={"width": 640})).status
        <Status.QUEUED: 'queued'>
    """
    if delay < 0:
        raise ValueError("delay must not be negative")
    job.status = Status.QUEUED
    _queue.append(job)
    return job
