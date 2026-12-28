#!/usr/bin/env bash
#
# Builds Kurlo.app for macOS with Wails v3.
#
# Wails v3 apps are plain Go binaries that embed frontend/dist, so the macOS
# bundle is assembled here: frontend build -> Go build (per arch) -> lipo ->
# Kurlo.app with rendered Info.plist and app icon -> ad-hoc codesign.
#
# Usage: build-app.sh [--arch universal|arm64|amd64] [--version VERSION]
#                     [--repo OWNER/REPO] [--skip-frontend] [--no-sign]

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
desktop_dir="$(cd "$script_dir/../.." && pwd)"
root_dir="$(cd "$desktop_dir/../.." && pwd)"
build_dir="$desktop_dir/build"
bin_dir="$build_dir/bin"
app_path="$bin_dir/Kurlo.app"

arch="universal"
version=""
repo="stormhop/kurlo"
skip_frontend=0
sign=1

while [[ $# -gt 0 ]]; do
  case "$1" in
    --arch) arch="${2:?--arch needs a value}"; shift 2 ;;
    --version) version="${2:?--version needs a value}"; shift 2 ;;
    --repo) repo="${2:?--repo needs a value}"; shift 2 ;;
    --skip-frontend) skip_frontend=1; shift ;;
    --no-sign) sign=0; shift ;;
    -h|--help) sed -n '2,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "build-app: unknown argument: $1" >&2; exit 1 ;;
  esac
done

case "$arch" in
  universal) arches=(arm64 amd64) ;;
  arm64|amd64) arches=("$arch") ;;
  *) echo "build-app: unsupported arch: $arch (expected universal, arm64 or amd64)" >&2; exit 1 ;;
esac

if [[ -z "$version" ]]; then
  version="$(git -C "$root_dir" describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || true)"
  version="${version:-dev}"
fi

if [[ $skip_frontend -eq 0 ]]; then
  echo "==> Building frontend"
  (cd "$root_dir" && npm run frontend:build)
fi

if [[ ! -f "$desktop_dir/frontend/dist/index.html" ]]; then
  echo "build-app: frontend/dist is missing — run without --skip-frontend first" >&2
  exit 1
fi

ldflags="-w -s -X 'github.com/stormhop/kurlo/apps/desktop/internal/api.appVersion=${version}' -X 'github.com/stormhop/kurlo/apps/desktop/internal/api.githubRepo=${repo}'"
min_macos="13.0"
go_cache="${GOCACHE:-$root_dir/.cache/go-build}"

mkdir -p "$bin_dir"

built=()
for target_arch in "${arches[@]}"; do
  out="$bin_dir/.kurlo-${target_arch}"
  echo "==> Building kurlo (darwin/${target_arch})"
  (
    cd "$desktop_dir"
    GOOS=darwin GOARCH="$target_arch" CGO_ENABLED=1 \
    CGO_CFLAGS="-mmacosx-version-min=${min_macos}" \
    CGO_LDFLAGS="-mmacosx-version-min=${min_macos}" \
    MACOSX_DEPLOYMENT_TARGET="$min_macos" \
    GOCACHE="$go_cache" \
    go build -tags production -trimpath -buildvcs=false -ldflags "$ldflags" -o "$out" .
  )
  built+=("$out")
done

if [[ ${#built[@]} -gt 1 ]]; then
  echo "==> Creating universal binary"
  lipo -create -output "$bin_dir/kurlo" "${built[@]}"
  rm -f "${built[@]}"
else
  mv -f "${built[0]}" "$bin_dir/kurlo"
fi

echo "==> Generating app icon"
icns="$script_dir/iconfile.icns"
if [[ ! -f "$icns" || "$build_dir/appicon.png" -nt "$icns" ]]; then
  tmp_dir="$(mktemp -d -t kurlo-icon)"
  trap 'rm -rf "$tmp_dir"' EXIT
  iconset="$tmp_dir/iconfile.iconset"
  mkdir -p "$iconset"
  src="$build_dir/appicon.png"
  for size in 16 32 128 256 512; do
    sips -z "$size" "$size" "$src" --out "$iconset/icon_${size}x${size}.png" >/dev/null
    double=$((size * 2))
    sips -z "$double" "$double" "$src" --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
  done
  iconutil -c icns "$iconset" -o "$icns"
  rm -rf "$tmp_dir"
  trap - EXIT
fi

echo "==> Rendering Info.plist"
rendered_plist="$build_dir/.kurlo-Info.plist"
python3 - "$desktop_dir/wails.json" "$script_dir/Info.plist" "$rendered_plist" <<'PY'
import json, re, sys
wails_json, template, out = sys.argv[1:4]
with open(wails_json, encoding="utf-8") as f:
    cfg = json.load(f)
info = cfg.get("info", {})
values = {
    "{{.Info.ProductName}}": info.get("productName") or cfg.get("name", "Kurlo"),
    "{{.OutputFilename}}": cfg.get("outputfilename", "kurlo"),
    "{{.Info.ProductVersion}}": info.get("productVersion", "0.1.0"),
    "{{.Info.Comments}}": info.get("comments", ""),
    "{{.Info.Copyright}}": info.get("copyright", ""),
}
with open(template, encoding="utf-8") as f:
    plist = f.read()
# No file associations or URL schemes are registered. The template blocks
# contain a nested range/end, so match the whole block through its closing end.
plist = re.sub(r"[ \t]*\{\{if \.Info\.FileAssociations\}\}.*?\{\{end\}\}\s*</array>\s*\{\{end\}\}\n?", "", plist, flags=re.S)
plist = re.sub(r"[ \t]*\{\{if \.Info\.Protocols\}\}.*?\{\{end\}\}\s*</array>\s*\{\{end\}\}\n?", "", plist, flags=re.S)
for key, value in values.items():
    plist = plist.replace(key, value)
if "{{" in plist:
    sys.exit("build-app: unrendered template marker left in Info.plist")
import os
os.makedirs(os.path.dirname(out), exist_ok=True)
with open(out, "w", encoding="utf-8") as f:
    f.write(plist)
PY

echo "==> Assembling Kurlo.app"
rm -rf "$app_path"
mkdir -p "$app_path/Contents/MacOS" "$app_path/Contents/Resources"
cp "$bin_dir/kurlo" "$app_path/Contents/MacOS/kurlo"
cp "$icns" "$app_path/Contents/Resources/iconfile.icns"
cp "$rendered_plist" "$app_path/Contents/Info.plist"
rm -f "$rendered_plist"
printf 'APPL????' > "$app_path/Contents/PkgInfo"

if [[ $sign -eq 1 ]]; then
  echo "==> Signing (ad-hoc)"
  codesign --force --deep --sign - "$app_path"
fi

echo "==> Built $app_path ($(file -b "$app_path/Contents/MacOS/kurlo" | cut -d: -f2 | xargs))"
