""":mod:`serialization`: turn jobs into plain data and back.

The docstrings in this module use the reStructuredText field-list style
(``:param:``, ``:returns:``, ``:raises:``) that Sphinx projects commonly
use, so the generated pages cover all three of the popular conventions.

.. note::
   The wire format is JSON. Binary payload values are not supported.

.. seealso::
   :class:`~docyard_demo_py.jobs.Job` for the record being serialized.
"""

import json
import warnings
from collections.abc import Mapping
from functools import cached_property
from typing import Any, ClassVar

from .errors import QueueError
from .jobs import Job, JobState, Payload, Priority

SCHEMA_VERSION: int = 2
"""Version number written into every serialized record."""


class SerializationError(QueueError):
    """Raised when a record cannot be encoded or decoded.

    :param message: A human-readable description of the failure.
    :type message: str
    :param field: Name of the offending field, if known.
    :type field: str or None
    """

    def __init__(self, message: str, field: str | None = None) -> None:
        super().__init__(message)
        self.field = field
        """Name of the offending field, if known."""


class JobCodec:
    """Encodes jobs as JSON documents and decodes them again.

    A codec is cheap to create and holds no state beyond its options, so a
    single instance can be shared freely.

    :param indent: Number of spaces used to indent the output. ``None``
        produces the most compact form.
    :type indent: int or None
    :param sort_keys: Sort object keys so that equal jobs encode equally.
    :type sort_keys: bool

    .. versionadded:: 0.2.0
    """

    content_type: ClassVar[str] = "application/json"
    """Media type of the documents this codec produces."""

    def __init__(self, indent: int | None = None, sort_keys: bool = True) -> None:
        self.indent = indent
        self.sort_keys = sort_keys

    @cached_property
    def options(self) -> dict[str, Any]:
        """The keyword arguments passed to :func:`json.dumps`.

        The value is computed once and cached on the instance.
        """
        return {"indent": self.indent, "sort_keys": self.sort_keys}

    def encode(self, job: Job[Any]) -> str:
        """Encode a job as a JSON document.

        :param job: The job to encode.
        :type job: Job
        :returns: The JSON text.
        :rtype: str
        :raises SerializationError: If the payload holds a value that JSON
            cannot represent.

        .. code-block:: python

            codec = JobCodec(indent=2)
            text = codec.encode(job)
        """
        record = {
            "schema": SCHEMA_VERSION,
            "id": job.id,
            "name": job.name,
            "payload": dict(job.payload),
            "priority": int(job.priority),
            "state": job.state.value,
        }
        try:
            return json.dumps(record, **self.options)
        except TypeError as exc:
            raise SerializationError(str(exc), field="payload") from exc

    def decode(self, text: str) -> Job[Any]:
        """Decode a job from a JSON document.

        :param text: A document produced by :meth:`encode`.
        :type text: str
        :returns: The decoded job.
        :rtype: Job
        :raises SerializationError: If the text is not valid JSON or a
            required field is missing.
        :raises ValueError: If the schema version is newer than
            :data:`SCHEMA_VERSION`.
        """
        try:
            record = json.loads(text)
        except json.JSONDecodeError as exc:
            raise SerializationError(f"invalid JSON: {exc.msg}") from exc
        if record.get("schema", SCHEMA_VERSION) > SCHEMA_VERSION:
            raise ValueError("record was written by a newer version")
        try:
            return Job(
                name=record["name"],
                payload=record.get("payload", {}),
                priority=Priority(record.get("priority", Priority.NORMAL)),
                id=record["id"],
                state=JobState(record.get("state", "pending")),
            )
        except KeyError as exc:
            raise SerializationError("missing field", field=str(exc.args[0])) from exc


def to_dict(job: Job[Any], *, include_state: bool = True) -> dict[str, Any]:
    """Convert a job to a plain dictionary.

    :param job: The job to convert.
    :param include_state: Include the ``state`` key. Pass ``False`` to get a
        record that can be compared across runs.
    :returns: A dictionary with string keys and JSON-compatible values.
    """
    out: dict[str, Any] = {"id": job.id, "name": job.name, "payload": dict(job.payload)}
    if include_state:
        out["state"] = job.state.value
    return out


def from_mapping(data: Mapping[str, Any]) -> Job[Any]:
    """Build a job from a mapping with the keys written by :func:`to_dict`.

    :param data: The mapping to read.
    :returns: The new job.
    :raises KeyError: If ``name`` is missing.
    """
    payload: Payload = data.get("payload", {})
    return Job(name=data["name"], payload=payload)


@warnings.deprecated("Use JobCodec.encode() instead.")
def dumps(job: Job[Any]) -> str:
    """Encode a job with the default options.

    .. deprecated:: 0.2.0
       Use :meth:`JobCodec.encode`, which accepts formatting options.

    :param job: The job to encode.
    :returns: The JSON text.
    """
    return JobCodec().encode(job)
