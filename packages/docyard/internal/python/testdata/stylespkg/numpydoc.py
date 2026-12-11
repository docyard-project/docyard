"""NumPy style."""


def clamp(value, low=0, high=1):
    """Limit a value to a range.

    Parameters
    ----------
    value : float
        The number to limit.
    low : float, optional
        Lower bound.
    high : float, optional
        Upper bound.

    Returns
    -------
    float
        The limited number.

    Warnings
    --------
    Not safe for NaN.
    """
    return min(max(value, low), high)


def split(text):
    """Split text in two.

    Returns
    -------
    head : str
        The first part.
    tail : str
        The rest.
    """
    return text[:1], text[1:]
