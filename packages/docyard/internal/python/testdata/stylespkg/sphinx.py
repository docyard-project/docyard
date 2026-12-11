"""Sphinx style."""


def shift(value: int, by: int = 1) -> int:
    """Add an offset.

    :param value: The number to shift.
    :param by: The offset.
    :returns: The shifted number.
    :raises ValueError: If the result overflows.

    .. versionadded:: 1.2
    """
    return value + by
