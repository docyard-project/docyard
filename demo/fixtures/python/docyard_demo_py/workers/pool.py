"""An asynchronous worker pool.

The functions and methods here are coroutines and asynchronous
generators, which API documentation should mark as such.
"""

import asyncio
import time
from collections.abc import AsyncIterator, Mapping

from ..errors import JobNotFoundError, JobTimeoutError
from ..jobs import HandlerFn, Job, JobResult, JobState
from ..queue import JobQueue

DEFAULT_CONCURRENCY = 4
"""Number of jobs a pool runs at the same time unless told otherwise."""


async def run_job[T](job: Job[T], handler: HandlerFn[T]) -> JobResult:
    """Run one job in a worker thread and enforce its timeout.

    Parameters
    ----------
    job : Job
        The job to run.
    handler : HandlerFn
        The callable that executes the payload.

    Returns
    -------
    JobResult
        The outcome. Exceptions raised by the handler are captured as a
        failed result and are not propagated.

    Raises
    ------
    JobTimeoutError
        If the handler runs longer than ``job.timeout`` seconds.
    """
    started = time.perf_counter()
    try:
        async with asyncio.timeout(job.timeout):
            value = await asyncio.to_thread(handler, job.payload)
    except TimeoutError:
        raise JobTimeoutError(job.id, job.timeout) from None
    except Exception:
        return JobResult(job.id, JobState.FAILED, None, time.perf_counter() - started)
    return JobResult(job.id, JobState.SUCCEEDED, value, time.perf_counter() - started)


class WorkerPool[T]:
    """Runs the jobs of one queue with bounded concurrency.

    The pool is an asynchronous context manager. Entering it has no
    effect; leaving it calls :meth:`stop`.

    Parameters
    ----------
    queue : JobQueue
        The queue to take jobs from.
    handlers : mapping of str to HandlerFn
        Handler for each job name.
    concurrency : int, optional
        Maximum number of jobs running at the same time.

    Examples
    --------
    >>> import asyncio
    >>> queue = JobQueue()
    >>> _ = queue.enqueue("double", {"n": 21})
    >>> pool = WorkerPool(queue, {"double": lambda p: p["n"] * 2})
    >>> [result.value for result in asyncio.run(pool.run())]
    [42]
    """

    def __init__(
        self,
        queue: JobQueue[T],
        handlers: Mapping[str, HandlerFn[T]],
        *,
        concurrency: int = DEFAULT_CONCURRENCY,
    ) -> None:
        self.queue = queue
        """The queue to take jobs from."""
        self.concurrency = concurrency
        """Maximum number of jobs running at the same time."""
        self._handlers = dict(handlers)
        self._stopped = False

    async def __aenter__(self) -> "WorkerPool[T]":
        return self

    async def __aexit__(self, *exc_info: object) -> None:
        await self.stop()

    def register(self, name: str, handler: HandlerFn[T]) -> None:
        """Add or replace the handler for a job name.

        Parameters
        ----------
        name : str
            Job name the handler serves.
        handler : HandlerFn
            The callable that executes matching jobs.
        """
        self._handlers[name] = handler

    async def results(self) -> AsyncIterator[JobResult]:
        """Run pending jobs and yield each result as soon as it is ready.

        This is an asynchronous generator. Results arrive in completion
        order, which can differ from queue order.

        Yields
        ------
        JobResult
            The outcome of one job.

        Raises
        ------
        JobNotFoundError
            If a job names a handler that was never registered.
        """
        limit = asyncio.Semaphore(self.concurrency)

        async def guarded(job: Job[T]) -> JobResult:
            async with limit:
                return await run_job(job, self._handlers[job.name])

        tasks = []
        for job in self.queue.drain():
            if self._stopped:
                break
            if job.name not in self._handlers:
                raise JobNotFoundError(f"no handler for {job.name!r}")
            tasks.append(asyncio.ensure_future(guarded(job)))
        for finished in asyncio.as_completed(tasks):
            yield await finished

    async def run(self) -> list[JobResult]:
        """Run every pending job and collect the results.

        Returns
        -------
        list of JobResult
            One result per job, in completion order.
        """
        return [result async for result in self.results()]

    async def stop(self) -> None:
        """Ask the pool to stop taking new jobs.

        Jobs that are already running finish normally.
        """
        self._stopped = True
