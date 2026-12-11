"""Tests for the ctypes FFI surface — the package's reason to exist.

This package shipped with an empty conftest.py, no tests, and no CI job, so
nothing verified that the CGO shared library it bundles could be loaded or
called at all.
"""

from __future__ import annotations

from pathlib import Path

import pytest

import docyard

from .conftest import requires_griffe, requires_shared_lib


@requires_shared_lib
@requires_griffe
def test_extract_returns_schema_files(python_config: Path) -> None:
    files = docyard.extract(python_config)
    assert isinstance(files, list) and files, "expected at least one schema file"

    (file,) = [f for f in files if f["name"] == "mypkg"]
    assert file["language"] == "python"

    ids = {item["id"] for item in file["items"]}
    assert "mypkg.add" in ids
    assert "mypkg.Widget" in ids


@requires_shared_lib
@requires_griffe
def test_extract_accepts_str_and_path(python_config: Path) -> None:
    assert docyard.extract(str(python_config)) == docyard.extract(python_config)


@requires_shared_lib
def test_extract_missing_config_raises(tmp_path: Path) -> None:
    with pytest.raises(RuntimeError, match="extraction failed"):
        docyard.extract(tmp_path / "does-not-exist.toml")
