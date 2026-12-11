"""`python -m docyard` / `docyard` — launch the bundled Go CLI.

The wheel ships the platform `docyard` Go binary next to this module. We exec it,
forwarding argv.
"""

from __future__ import annotations

import os
import sys
from pathlib import Path


def _binary() -> Path:
    override = os.environ.get("DOCYARD_BIN")
    if override:
        path = Path(override)
        if path.exists():
            return path
        raise SystemExit(
            f"docyard: DOCYARD_BIN is set to {override!r} but that path does not exist."
        )
    name = "docyard.exe" if sys.platform == "win32" else "docyard"
    bundled = Path(__file__).resolve().parent / name
    if bundled.exists():
        return bundled
    raise SystemExit(
        "docyard: CLI binary not found in package — reinstall `docyard`, "
        "or set DOCYARD_BIN to a docyard binary."
    )


def main() -> int:
    binary = _binary()
    env = dict(os.environ)
    args = [str(binary), *sys.argv[1:]]
    if sys.platform == "win32":
        import subprocess

        return subprocess.run(args, env=env).returncode
    os.execve(str(binary), args, env)


if __name__ == "__main__":
    raise SystemExit(main())
