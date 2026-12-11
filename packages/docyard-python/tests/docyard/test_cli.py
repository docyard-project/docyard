"""The console entrypoint must launch the bundled Go binary."""

from __future__ import annotations

import subprocess
import sys


def test_module_entrypoint_runs() -> None:
    proc = subprocess.run(
        [sys.executable, "-m", "docyard", "--help"],
        capture_output=True,
        text=True,
        timeout=120,
    )
    assert proc.returncode == 0, proc.stderr
    assert "extract" in proc.stdout
