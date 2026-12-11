"""Hatchling build hook — compiles the Go shared library and stages it into the wheel.

Each wheel build produces the cgo c-shared library (CGO_ENABLED=1) and
stages it inside the Python package so `import docyard` finds it next to
_ffi.py and loads it through ctypes.

Set DOCYARD_SKIP_SHAREDLIB=1 to skip the shared library build — useful
for host-only dev builds without a C cross-toolchain.

The target platform is taken from HATCH_GOOS / HATCH_GOARCH env vars (set
by the release CI matrix) or, when absent, from the host machine. The
resulting wheel carries a platform-specific tag.
"""

from __future__ import annotations

import os
import platform
import shutil
import subprocess
from pathlib import Path

from hatchling.builders.hooks.plugin.interface import BuildHookInterface

# The Linux tags name the glibc the release builds against (the
# manylinux_2_28 containers); the macOS tags name the oldest macOS the Go
# toolchain supports.
_WHEEL_PLATFORMS = {
    ("linux", "amd64"): "manylinux_2_28_x86_64",
    ("linux", "arm64"): "manylinux_2_28_aarch64",
    ("darwin", "amd64"): "macosx_11_0_x86_64",
    ("darwin", "arm64"): "macosx_11_0_arm64",
    ("windows", "amd64"): "win_amd64",
}


def _shared_lib_name(goos: str) -> str:
    if goos == "linux":
        return "libdocyard.so"
    if goos == "darwin":
        return "libdocyard.dylib"
    if goos == "windows":
        return "docyard.dll"
    raise RuntimeError(f"unsupported GOOS for shared library: {goos}")


class GoBuildHook(BuildHookInterface):
    PLUGIN_NAME = "custom"

    def initialize(self, version, build_data):
        is_wheel = self.target_name == "wheel"
        is_editable = self.target_name == "editable"
        if not is_wheel and not is_editable:
            return

        goos = os.environ.get("HATCH_GOOS") or _default_goos()
        goarch = os.environ.get("HATCH_GOARCH") or _default_goarch()
        key = (goos, goarch)
        if key not in _WHEEL_PLATFORMS:
            raise RuntimeError(
                f"Unsupported target: GOOS={goos} GOARCH={goarch}. "
                f"Set HATCH_GOOS/HATCH_GOARCH to one of: {sorted(_WHEEL_PLATFORMS)}"
            )

        root = Path(self.root)
        # Go source is at packages/docyard/ — one level up from this package.
        go_root = root.parent / "docyard"
        out_dir = root / "build" / f"{goos}-{goarch}"
        out_dir.mkdir(parents=True, exist_ok=True)

        # The command line embeds the theme and site template; pack them with
        # the host toolchain before GOOS/GOARCH select the target.
        subprocess.run(["go", "generate", "./internal/site"], check=True, cwd=go_root)

        base_env = dict(os.environ)
        base_env["GOOS"] = goos
        base_env["GOARCH"] = goarch

        force_include = {}

        # Shared library: only needed for wheel builds and explicit editable opt-in.
        # Editable installs skip it by default since the CLI works without CGO.
        if not _truthy_env("DOCYARD_SKIP_SHAREDLIB") and (is_wheel or _truthy_env("DOCYARD_BUILD_SHAREDLIB")):
            lib_name = _shared_lib_name(goos)
            lib_out_path = out_dir / lib_name
            lib_env = dict(base_env)
            lib_env["CGO_ENABLED"] = "1"
            subprocess.run(
                [
                    "go",
                    "build",
                    "-buildmode=c-shared",
                    "-trimpath",
                    "-ldflags",
                    "-s -w",
                    "-o",
                    str(lib_out_path),
                    "./cmd/docyard-lib",
                ],
                check=True,
                env=lib_env,
                cwd=go_root,
            )
            pkg_dir = root / "sources" / "docyard"
            pkg_lib_path = pkg_dir / lib_name
            shutil.copyfile(lib_out_path, pkg_lib_path)
            if is_wheel:
                self._staged_lib_path = pkg_lib_path
                force_include[str(pkg_lib_path)] = f"docyard/{lib_name}"

        # Build the docyard CLI binary (pure Go, no cgo) and stage it into the
        # package so `python -m docyard` can exec it.
        if not _truthy_env("DOCYARD_SKIP_CLI"):
            cli_name = "docyard.exe" if goos == "windows" else "docyard"
            cli_out_path = out_dir / cli_name
            cli_env = dict(base_env)
            cli_env["CGO_ENABLED"] = "0"
            subprocess.run(
                [
                    "go",
                    "build",
                    "-trimpath",
                    "-ldflags",
                    "-s -w -X github.com/docyard-project/docyard/packages/docyard/internal/version.Version="
                    + self.metadata.version,
                    "-o",
                    str(cli_out_path),
                    "./cmd/docyard",
                ],
                check=True,
                env=cli_env,
                cwd=go_root,
            )
            pkg_dir = root / "sources" / "docyard"
            pkg_cli_path = pkg_dir / cli_name
            shutil.copyfile(cli_out_path, pkg_cli_path)
            os.chmod(pkg_cli_path, 0o755)
            if is_wheel:
                # For wheel builds: record for cleanup in finalize() after packaging.
                self._staged_cli_path = pkg_cli_path
                force_include[str(pkg_cli_path)] = f"docyard/{cli_name}"
            # For editable builds: leave the binary in sources/docyard/ so it is
            # reachable via the .pth-extended sys.path without any copying.

        if is_wheel:
            if force_include:
                existing = build_data.get("force_include") or {}
                existing.update(force_include)
                build_data["force_include"] = existing

            build_data["pure_python"] = False
            build_data["infer_tag"] = False
            build_data["tag"] = f"py3-none-{_WHEEL_PLATFORMS[key]}"

    def finalize(self, version, build_data, artifact_path):
        # Only remove staged artifacts for wheel builds; editable builds keep
        # the binary in sources/docyard/ so it remains accessible via sys.path.
        if self.target_name != "wheel":
            return
        for attr in ("_staged_lib_path", "_staged_cli_path"):
            path = getattr(self, attr, None)
            if path is not None:
                try:
                    Path(path).unlink()
                except FileNotFoundError:
                    pass


def _truthy_env(name: str) -> bool:
    return os.environ.get(name, "").strip().lower() in ("1", "true", "yes", "on")


def _default_goos() -> str:
    s = platform.system().lower()
    return {"linux": "linux", "darwin": "darwin", "windows": "windows"}.get(s, s)


def _default_goarch() -> str:
    m = platform.machine().lower()
    return {
        "x86_64": "amd64",
        "amd64": "amd64",
        "aarch64": "arm64",
        "arm64": "arm64",
    }.get(m, m)
