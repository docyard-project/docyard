#!/usr/bin/env bash
# Builds the Linux wheel inside a manylinux_2_28 container, so the C library
# in it only needs the glibc that tag promises. Run by release.yml with the
# repository mounted at /work:
#
#   docker run --rm -v "$PWD:/work" -e GO_VERSION=1.24.0 -e HATCH_GOARCH=amd64 \
#     quay.io/pypa/manylinux_2_28_x86_64 bash /work/.github/scripts/build-wheel-linux.sh
#
# The wheel lands in /work/dist and is installed and run once before the
# script succeeds.
set -euo pipefail

: "${GO_VERSION:?set the Go version to build with}"
: "${HATCH_GOARCH:?amd64 or arm64}"

case "$HATCH_GOARCH" in
  amd64) go_archive="go${GO_VERSION}.linux-amd64.tar.gz" ;;
  arm64) go_archive="go${GO_VERSION}.linux-arm64.tar.gz" ;;
  *) echo "unsupported HATCH_GOARCH=$HATCH_GOARCH" >&2; exit 1 ;;
esac

curl -fsSL "https://go.dev/dl/${go_archive}" -o /tmp/go.tgz
tar -C /usr/local -xzf /tmp/go.tgz
export PATH=/usr/local/go/bin:$PATH
export HATCH_GOOS=linux
# The checkout is mounted from the host under another owner, so git refuses
# to read it and Go's VCS stamping fails. The version comes from -ldflags.
export GOFLAGS=-buildvcs=false

python=/opt/python/cp313-cp313/bin/python
"$python" -m pip install --quiet uv

cd /work/packages/docyard-python
"$python" -m uv build --wheel --python "$python" --out-dir /work/dist

wheel=$(ls /work/dist/docyard-*-manylinux_2_28_*.whl)
echo "built $wheel"

# Install into a clean environment and run the command and the binding.
"$python" -m venv /tmp/smoke
/tmp/smoke/bin/pip install --quiet "$wheel"
cd "$(mktemp -d)"
/tmp/smoke/bin/docyard --version
/tmp/smoke/bin/docyard init
test -f docyard.toml
/tmp/smoke/bin/python -c "import docyard; print(docyard.extract)"

# The files were created as root; the runner user must be able to upload them.
chown -R "$(stat -c '%u:%g' /work)" /work/dist
