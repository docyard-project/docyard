"""Jobs and the states they pass through."""

from __future__ import annotations

import enum
from typing import Any


class Status(enum.Enum):
    """The state of a job."""

    QUEUED = "queued"
    """Waiting for a worker."""
    RUNNING = "running"
    """Taken by a worker."""
    FAILED = "failed"
    """Raised an error on its last attempt."""
    DONE = "done"
    """Finished without an error."""


class Job:
    """A unit of work for a worker to run.

    Args:
        name: The task the job runs.
        payload: Arguments passed to the task.
        priority: Jobs with a higher priority run first.
        retries: Attempts after the first one fails.

    Attributes:
        status: Where the job is in its life.
        attempts: How often the job has run.
    """

    def __init__(
        self,
        name: str,
        payload: dict[str, Any] | None = None,
        *,
        priority: int = 0,
        retries: int = 0,
    ) -> None:
        self.name = name
        self.payload = payload or {}
        self.priority = priority
        self.retries = retries
        self.status = Status.QUEUED
        self.attempts = 0

    @property
    def can_retry(self) -> bool:
        """Whether a failed job has attempts left."""
        return self.status is Status.FAILED and self.attempts <= self.retries

    def wait(self, base: float = 1.0) -> float:
        """Seconds to wait before the next attempt.

        The wait doubles with each attempt: `base * 2 ** (attempts - 1)`.

        Args:
            base: The wait before the second attempt.

        Returns:
            The wait in seconds, or `0.0` before the first attempt.
        """
        if self.attempts == 0:
            return 0.0
        return base * 2 ** (self.attempts - 1)
