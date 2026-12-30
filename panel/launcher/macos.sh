#!/bin/sh
# Assemble LastHop.app around a built lasthop-panel binary (macOS only).
#   sh panel/launcher/macos.sh [path/to/lasthop-panel] [output/dir]
set -eu
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
parent_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../.." && pwd)

# Support running both from the repository root (panel/launcher/macos.sh) and
# from an extracted release archive (launcher/macos.sh next to lasthop-panel).
if [ -n "${1:-}" ]; then
  bin=$1
elif [ -x "$parent_dir/lasthop-panel" ]; then
  bin="$parent_dir/lasthop-panel"
else
  bin="$repo_root/lasthop-panel"
fi

if [ -n "${2:-}" ]; then
  out=$2
elif [ -f "$repo_root/go.mod" ]; then
  out="$repo_root/dist"
else
  out="$parent_dir"
fi

if [ ! -x "$bin" ]; then
  echo "找不到可执行文件 $bin，请先执行 go build -trimpath -o lasthop-panel ./panel" >&2
  exit 1
fi

app="$out/LastHop.app"
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp "$bin" "$app/Contents/MacOS/lasthop-panel"
cp "$script_dir/Info.plist" "$app/Contents/Info.plist"
cp "$script_dir/AppIcon.icns" "$app/Contents/Resources/AppIcon.icns"

for notice in \
  "$repo_root/LICENSE" \
  "$repo_root/THIRD_PARTY_NOTICES.md" \
  "$parent_dir/LICENSE" \
  "$parent_dir/THIRD_PARTY_NOTICES.md"; do
  if [ -f "$notice" ]; then
    cp "$notice" "$app/Contents/Resources/"
  fi
done

for name in LICENSE-element-plus LICENSE-webview2 LICENSE-go-winloader LICENSE-webview2-sdk LICENSE-x-sys; do
  for notice in "$repo_root/licenses/$name" "$parent_dir/$name"; do
    if [ -f "$notice" ]; then
      cp "$notice" "$app/Contents/Resources/"
    fi
  done
done

chmod 755 "$app/Contents/MacOS/lasthop-panel"
if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "$app" >/dev/null 2>&1 || echo "提示：ad-hoc 签名失败，app 仍可在本机运行" >&2
fi
echo "$app"
