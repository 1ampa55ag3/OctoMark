#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
VERSION="${VERSION:-1.0.0}"
TARGET="${1:-all}"
SIGN_ID="${SIGN_IDENTITY:-}"
if [[ -z "${SIGN_ID}" ]] && command -v security >/dev/null 2>&1; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | sed -n 's/.*"\(Developer ID Application: [^"]*\)".*/\1/p' | head -n 1 || true)"
fi

mkdir -p "${DIST_DIR}"

build_macos() {
  echo "==> [macOS arm64] Building CGO_ENABLED=0 binary..."
  local app_dir="${DIST_DIR}/OctoMarkGo.app"
  local macos_dir="${app_dir}/Contents/MacOS"
  local res_dir="${app_dir}/Contents/Resources"
  rm -rf "${app_dir}"
  mkdir -p "${macos_dir}" "${res_dir}"

  (
    cd "${ROOT_DIR}"
    CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
      go build -trimpath -ldflags "-s -w" -o "${macos_dir}/OctoMarkGo" .
  )

  # 生成 macOS 全尺寸 .icns 图标
  local icon_src="${ROOT_DIR}/Resources/OctoMarkGoIcon.png"
  if [[ -f "${icon_src}" ]] && command -v iconutil >/dev/null 2>&1; then
    local iconset="/tmp/OctoMarkGo.iconset"
    rm -rf "${iconset}"
    mkdir -p "${iconset}"
    for sz in 16 32 128 256 512; do
      sips -z "${sz}" "${sz}" "${icon_src}" --out "${iconset}/icon_${sz}x${sz}.png" >/dev/null
      local sz2=$((sz * 2))
      sips -z "${sz2}" "${sz2}" "${icon_src}" --out "${iconset}/icon_${sz}x${sz}@2x.png" >/dev/null
    done
    iconutil -c icns "${iconset}" -o "${res_dir}/OctoMarkGo.icns"
    rm -rf "${iconset}"
  fi

  cat > "${app_dir}/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key>
  <string>OctoMarkGo</string>
  <key>CFBundleDisplayName</key>
  <string>OctoMarkGo</string>
  <key>CFBundleIdentifier</key>
  <string>cn.octocraft.octomark.go</string>
  <key>CFBundleExecutable</key>
  <string>OctoMarkGo</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>CFBundleShortVersionString</key>
  <string>${VERSION}</string>
  <key>CFBundleIconFile</key>
  <string>OctoMarkGo.icns</string>
  <key>LSMinimumSystemVersion</key>
  <string>13.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key>
      <string>PDF Document</string>
      <key>CFBundleTypeRole</key>
      <string>Viewer</string>
      <key>LSItemContentTypes</key>
      <array>
        <string>com.adobe.pdf</string>
      </array>
    </dict>
  </array>
</dict>
</plist>
EOF

  local ent_file="${ROOT_DIR}/Resources/entitlements.plist"
  if [[ "${SKIP_SIGN:-0}" != "1" ]] && [[ -n "${SIGN_ID}" ]] && security find-identity -v -p codesigning 2>/dev/null | grep -Fq "${SIGN_ID}"; then
    echo "==> Signing OctoMarkGo.app with ${SIGN_ID} (Hardened Runtime + wazero JIT entitlements)..."
    codesign --force --deep --options runtime --timestamp --entitlements "${ent_file}" --sign "${SIGN_ID}" "${app_dir}"
    codesign --verify --deep --strict "${app_dir}"
  else
    echo "==> Applying ad-hoc local signature to OctoMarkGo.app..."
    codesign --force --deep --entitlements "${ent_file}" --sign - "${app_dir}"
  fi

  echo "    Built: ${app_dir} ($(du -sh "${app_dir}" | awk '{print $1}'))"
}

build_windows() {
  echo "==> [Windows amd64] Cross-compiling CGO_ENABLED=0 GUI executable..."
  local out="${DIST_DIR}/OctoMarkGo-windows-amd64.exe"
  (
    cd "${ROOT_DIR}"
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
      go build -trimpath -ldflags "-H=windowsgui -s -w" -o "${out}" .
  )
  echo "    Built: ${out} ($(du -sh "${out}" | awk '{print $1}'))"
}

build_linux() {
  echo "==> [Linux amd64] Cross-compiling CGO_ENABLED=0 executable..."
  local out="${DIST_DIR}/OctoMarkGo-linux-amd64"
  (
    cd "${ROOT_DIR}"
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
      go build -trimpath -ldflags "-s -w" -o "${out}" .
  )
  echo "    Built: ${out} ($(du -sh "${out}" | awk '{print $1}'))"
}

case "${TARGET}" in
  all)
    build_macos
    build_windows
    build_linux
    ;;
  macos)
    build_macos
    ;;
  windows)
    build_windows
    ;;
  linux)
    build_linux
    ;;
  *)
    echo "Usage: $0 [all|macos|windows|linux]"
    exit 1
    ;;
esac

echo "==> Done."
