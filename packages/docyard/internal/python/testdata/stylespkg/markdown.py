"""Markdown inside a Google-style docstring."""


def render(text: str) -> str:
    """Render text.

    # Usage

    Call it as `render("x")`. A generic <T> is escaped, and *args stay literal.

    ```
    render("a")
    ```

    Args:
        text: The input.
    """
    return text
