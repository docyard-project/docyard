"""ctypes-based loader for the libdocyard shared library.

Locates the platform-appropriate library next to this package, or honors
$DOCYARD_LIB for development builds. docyard_extract takes a config-file
path and returns a JSON string allocated by Go; we copy it into a Python
str and release the Go allocation through docyard_free.
"""

from __future__ import annotations

import ctypes
import os
import sys
from pathlib import Path


def _libname() -> str:
    if sys.platform.startswith("linux"):
        return "libdocyard.so"
    if sys.platform == "darwin":
        return "libdocyard.dylib"
    if sys.platform == "win32":
        return "docyard.dll"
    raise RuntimeError(f"docyard: unsupported platform: {sys.platform}")


def _find_lib() -> Path:
    env = os.environ.get("DOCYARD_LIB")
    if env:
        p = Path(env)
        if not p.exists():
            raise FileNotFoundError(f"DOCYARD_LIB={env!s} not found")
        return p
    here = Path(__file__).resolve().parent
    p = here / _libname()
    if p.exists():
        return p
    raise FileNotFoundError(
        f"docyard: shared library {_libname()!r} not found next to {here}. "
        "Build it with: cd packages/docyard && "
        "CGO_ENABLED=1 go build -buildmode=c-shared -o libdocyard.so ./cmd/docyard-lib  "
        "then set DOCYARD_LIB to the resulting file."
    )


_LIB: ctypes.CDLL = ctypes.CDLL(str(_find_lib()))

# Use c_void_p (not c_char_p) so ctypes does not auto-copy and free the
# returned buffer; we own the pointer and pass it back to docyard_free.
_LIB.docyard_extract.argtypes = [ctypes.c_char_p]
_LIB.docyard_extract.restype = ctypes.c_void_p

_LIB.docyard_free.argtypes = [ctypes.c_void_p]
_LIB.docyard_free.restype = None


def extract_raw(config_path: str) -> str:
    """Call docyard_extract and return the raw JSON string."""
    ptr = _LIB.docyard_extract(config_path.encode("utf-8"))
    if not ptr:
        raise RuntimeError("docyard_extract returned NULL")
    try:
        return ctypes.string_at(ptr).decode("utf-8")
    finally:
        _LIB.docyard_free(ptr)
