"""docyard — Python bindings for the docyard documentation generator."""

from __future__ import annotations

import json
from pathlib import Path

__all__ = ["extract"]


def extract(config_path: str | Path) -> list[dict]:
    """Run extraction for all APIs defined in the given docyard config file.

    Returns a list of schema.File objects as plain dicts (keys: docyard,
    language, name, version, items). Raises RuntimeError on failure.

    The native extraction library is imported lazily so that the CLI launcher
    (`python -m docyard`) works even when only the CLI binary is installed.
    """
    from docyard._ffi import extract_raw

    raw = extract_raw(str(config_path))
    data = json.loads(raw)
    if isinstance(data, dict) and "error" in data:
        raise RuntimeError(f"docyard: extraction failed: {data['error']}")
    return data
