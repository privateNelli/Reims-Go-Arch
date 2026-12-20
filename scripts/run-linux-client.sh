#!/bin/sh
# Launch the Linux desktop client. WebKitGTK looks for helper processes under
# the distribution libexec directory; when that directory is absent, overlay the
# extracted helpers used by a local pkg-config prefix.
set -eu

self_dir=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
if [ -x "$self_dir/reims-go.bin" ]; then
  client_dir=$self_dir
  repo_root=$(CDPATH= cd -- "$self_dir/../../.." && pwd)
  binary="$client_dir/reims-go.bin"
else
  repo_root=$(CDPATH= cd -- "$self_dir/.." && pwd)
  client_dir="$repo_root/.debug/runs/linux-client"
  binary="$client_dir/reims-go.bin"
  if [ ! -x "$binary" ]; then
    binary="$client_dir/reims-go"
  fi
fi
if [ ! -x "$binary" ]; then
  echo "Linux client binary is missing. Run: node scripts/build-linux.mjs" >&2
  exit 1
fi

prepend_lib_path() {
  if [ -d "$1" ]; then
    LD_LIBRARY_PATH="$1${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
    export LD_LIBRARY_PATH
  fi
}
prepend_lib_path "$repo_root/.debug/cache/linux-runtime/sysroot/usr/lib"
prepend_lib_path "$repo_root/.debug/cache/webkit2gtk-4.1/root/usr/lib"

helper_ready() {
  [ -x /usr/lib/webkit2gtk-4.1/WebKitNetworkProcess ] ||
    [ -x /usr/lib/x86_64-linux-gnu/webkit2gtk-4.1/WebKitNetworkProcess ]
}

if helper_ready; then
  exec "$binary" "$@"
fi

helpers="$repo_root/.debug/cache/webkit2gtk-4.1/root/usr/lib/webkit2gtk-4.1"
if [ ! -x "$helpers/WebKitNetworkProcess" ]; then
  echo "WebKitGTK 4.1 helpers are missing. On Arch Linux install webkit2gtk-4.1." >&2
  exit 1
fi
if ! command -v bwrap >/dev/null 2>&1; then
  echo "WebKitGTK 4.1 helpers are missing and bubblewrap is unavailable. On Arch Linux install webkit2gtk-4.1." >&2
  exit 1
fi

overlay_root="$repo_root/.debug/tmp/webkit-overlay"
rm -rf "$overlay_root"
mkdir -p "$overlay_root/upper" "$overlay_root/work"

exec bwrap --bind / / --dev-bind /dev /dev --proc /proc \
  --overlay-src /usr/lib \
  --overlay "$overlay_root/upper" "$overlay_root/work" /usr/lib \
  --dir /usr/lib/webkit2gtk-4.1 \
  --bind "$helpers" /usr/lib/webkit2gtk-4.1 \
  -- "$binary" "$@"
