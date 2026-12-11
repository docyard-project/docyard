"""A small in-memory job queue used to demonstrate Python API extraction.

The package models a job queue the way a real library would: value types
for jobs, a queue with pluggable storage, worker pools that drain it, and
an exception hierarchy. Every module is written to exercise a different
part of what a reader expects from generated API documentation.

The public surface is split across these modules.

``jobs``
    Enumerations, dataclasses, typed dictionaries, and type aliases.
``queue``
    The generic :class:`~docyard_demo_py.queue.JobQueue` class.
``protocols``
    Structural protocols and abstract base classes for extension points.
``errors``
    The exception hierarchy.
``serialization``
    JSON encoding of jobs, documented in the reStructuredText style.
``metrics``
    Counters and timing statistics, with a NumPy-style module docstring.
``workers``
    A subpackage with a worker pool and scheduling helpers.

Names re-exported here (``RetryPolicy`` and ``exponential_backoff``) are
defined in a private module and documented at their public location.

Examples
--------
>>> from docyard_demo_py.queue import JobQueue
>>> queue = JobQueue("emails")
>>> job = queue.enqueue("send_welcome", {"user_id": 7})
>>> queue.dequeue().name
'send_welcome'
"""

from ._backoff import RetryPolicy, exponential_backoff

__all__ = [
    "DEFAULT_QUEUE_NAME",
    "RetryPolicy",
    "exponential_backoff",
]

__version__ = "0.2.0"

DEFAULT_QUEUE_NAME: str = "default"
"""Name given to a queue when the caller does not choose one."""
