"""Retry timing helpers.

This module is private. Its public names are re-exported from the package
root, which is where they appear in the generated documentation.
"""

from dataclasses import dataclass


def exponential_backoff(
    attempt: int,
    *,
    base: float = 0.5,
    factor: float = 2.0,
    cap: float = 60.0,
) -> float:
    """Compute the delay before a retry attempt.

    The delay grows geometrically with the attempt number and is clamped
    to ``cap``.

    Parameters
    ----------
    attempt : int
        One-based number of the attempt that is about to run.
    base : float, optional
        Delay in seconds before the first retry.
    factor : float, optional
        Multiplier applied for every further attempt.
    cap : float, optional
        Upper bound on the returned delay, in seconds.

    Returns
    -------
    float
        Delay in seconds.

    Raises
    ------
    ValueError
        If ``attempt`` is less than one.

    Examples
    --------
    >>> exponential_backoff(1)
    0.5
    >>> exponential_backoff(4)
    4.0
    >>> exponential_backoff(20, cap=10.0)
    10.0
    """
    if attempt < 1:
        raise ValueError("attempt must be at least 1")
    return min(cap, base * factor ** (attempt - 1))


@dataclass(frozen=True)
class RetryPolicy:
    """How often and how patiently a failed job is retried.

    Parameters
    ----------
    max_attempts : int
        Total number of attempts, including the first one.
    base_delay : float
        Delay in seconds before the first retry.
    factor : float
        Growth factor between consecutive delays.

    Examples
    --------
    >>> policy = RetryPolicy(max_attempts=3)
    >>> policy.delays()
    [0.5, 1.0]
    """

    max_attempts: int = 5
    """Total number of attempts, including the first one."""

    base_delay: float = 0.5
    """Delay in seconds before the first retry."""

    factor: float = 2.0
    """Growth factor between consecutive delays."""

    def should_retry(self, attempts: int) -> bool:
        """Report whether a job that has run ``attempts`` times may run again.

        Parameters
        ----------
        attempts : int
            Number of attempts made so far.

        Returns
        -------
        bool
            ``True`` while attempts remain.
        """
        return attempts < self.max_attempts

    def delays(self) -> list[float]:
        """List the delay before each retry this policy allows.

        Returns
        -------
        list of float
            One delay per retry, in seconds.
        """
        return [
            exponential_backoff(n, base=self.base_delay, factor=self.factor)
            for n in range(1, self.max_attempts)
        ]
