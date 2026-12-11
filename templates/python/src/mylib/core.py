"""Core functions for mylib."""


def greet(name: str) -> str:
    """Return a greeting message.

    Parameters
    ----------
    name
        The name to greet.

    Returns
    -------
    str
        A greeting string.
    """
    return f"Hello, {name}!"


def add(a: float, b: float) -> float:
    """Add two numbers.

    Parameters
    ----------
    a
        First operand.
    b
        Second operand.

    Returns
    -------
    float
        The sum of *a* and *b*.
    """
    return a + b
