"""Private implementation module."""


class Hidden:
    """Defined in a private module, documented where it is exported."""

    def reveal(self) -> str:
        """Return the secret."""
        return "x"


def secret() -> int:
    """Not exported anywhere."""
    return 1
