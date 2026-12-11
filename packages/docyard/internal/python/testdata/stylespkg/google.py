"""Google style."""


def scale(value: float, *, factor: float = 2.0) -> float:
    """Multiply a value.

    Args:
        value: The number to scale.
        factor (int): Multiplier. The annotation wins over this type.
        ghost: Not a parameter of the function.

    Returns:
        The scaled number.

    Raises:
        ValueError: If ``factor`` is zero.

    Note:
        Scaling is exact for powers of two.
    """
    return value * factor
