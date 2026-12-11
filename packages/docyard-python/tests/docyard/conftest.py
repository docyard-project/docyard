"""Shared fixtures.

The bindings are only meaningful against the compiled artifacts the wheel
stages next to the package (libdocyard.so and the docyard binary), so the
suite skips wholesale on a bare source checkout rather than failing.
"""

from __future__ import annotations

import json
import shutil
import subprocess
from pathlib import Path

import pytest

FIXTURES = Path(__file__).parent / "fixtures"


def _shared_lib_available() -> bool:
    try:
        from docyard._ffi import _find_lib
    except Exception:
        return False
    try:
        _find_lib()
    except Exception:
        return False
    return True


requires_shared_lib = pytest.mark.skipif(
    not _shared_lib_available(),
    reason="libdocyard not staged — build and install the wheel, or set DOCYARD_LIB",
)

def _extractor_python() -> str | None:
    """The interpreter the Go extractor will run.

    Mirrors internal/python's runScript, which prefers python3 and falls back
    to python. Checking only python3 would skip these tests on any environment
    where extraction actually works through `python` — Windows, most obviously.
    """
    for name in ("python3", "python"):
        if shutil.which(name):
            return name
    return None


def _griffe_available() -> bool:
    """Whether griffe imports in the interpreter the extractor will use.

    Probing the *test* interpreter would be the wrong question: extraction runs
    in a subprocess that need not be this interpreter, and griffe has to be
    importable there.
    """
    python = _extractor_python()
    if python is None:
        return False
    probe = subprocess.run(
        [python, "-c", "import griffe"],
        capture_output=True,
        timeout=60,
        check=False,
    )
    return probe.returncode == 0


requires_griffe = pytest.mark.skipif(
    not _griffe_available(),
    reason=(
        "no python interpreter with griffe — install it for the interpreter "
        "the extractor uses: pip install griffe"
    ),
)


@pytest.fixture
def python_config(tmp_path: Path) -> Path:
    """A docyard.toml extracting the fixture package, written to tmp_path."""
    src = json.dumps(str(FIXTURES / "mypkg"))  # a JSON string is a TOML string
    path = tmp_path / "docyard.toml"
    path.write_text(
        f'[[api]]\nlanguage = "python"\nname = "mypkg"\nsrc = {src}\n',
        encoding="utf-8",
    )
    return path
