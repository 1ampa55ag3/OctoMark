#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

APP_NAME="OctoMark"
DISPLAY_NAME="OctoMark"
BUNDLE_ID="${BUNDLE_ID:-cn.octocraft.octomark}"
DIST_APP="$REPO_ROOT/dist/${APP_NAME}.app"
BUILD_TMP="$REPO_ROOT/.build/app_bundle"
ICON_SRC="$REPO_ROOT/Resources/OctoMarkIcon.png"

echo "==> [1/4] Building Release binary (Swift 6.2)..."
cd "$REPO_ROOT"
swift build -c release
BIN_PATH="$REPO_ROOT/.build/release/$APP_NAME"
test -x "$BIN_PATH"
test -f "$ICON_SRC"

echo "==> [2/4] Generating macOS AppIcon.icns from OctoMarkIcon.png..."
rm -rf "$BUILD_TMP"
mkdir -p "$BUILD_TMP/AppIcon.iconset"

swift - "$ICON_SRC" "$BUILD_TMP/AppIcon.iconset" <<'SWIFT'
import AppKit
import CoreGraphics
import Foundation

let srcURL = URL(fileURLWithPath: CommandLine.arguments[1])
let outDir = URL(fileURLWithPath: CommandLine.arguments[2])

guard let nsSrc = NSImage(contentsOf: srcURL),
      let cgSrc = nsSrc.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
    fputs("Failed to load icon source: \(srcURL.path)\n", stderr)
    exit(1)
}

let sizes: [(name: String, px: Int)] = [
    ("icon_16x16.png", 16),
    ("icon_16x16@2x.png", 32),
    ("icon_32x32.png", 32),
    ("icon_32x32@2x.png", 64),
    ("icon_128x128.png", 128),
    ("icon_128x128@2x.png", 256),
    ("icon_256x256.png", 256),
    ("icon_256x256@2x.png", 512),
    ("icon_512x512.png", 512),
    ("icon_512x512@2x.png", 1024),
]

for item in sizes {
    let px = item.px
    let size = CGFloat(px)
    let cs = CGColorSpaceCreateDeviceRGB()
    let ctx = CGContext(
        data: nil,
        width: px,
        height: px,
        bitsPerComponent: 8,
        bytesPerRow: 0,
        space: cs,
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
    )!

    ctx.interpolationQuality = .high
    ctx.setAllowsAntialiasing(true)
    ctx.setShouldAntialias(true)

    let margin = size * 0.088
    let tileRect = CGRect(x: margin, y: margin, width: size - margin * 2, height: size - margin * 2)
    let cornerRadius = tileRect.width * 0.225
    let squircle = CGPath(roundedRect: tileRect, cornerWidth: cornerRadius, cornerHeight: cornerRadius, transform: nil)

    ctx.saveGState()
    ctx.setShadow(
        offset: CGSize(width: 0, height: -size * 0.022),
        blur: size * 0.042,
        color: CGColor(red: 0, green: 0.04, blue: 0.14, alpha: 0.36)
    )
    ctx.setFillColor(CGColor(red: 0.04, green: 0.20, blue: 0.65, alpha: 1))
    ctx.addPath(squircle)
    ctx.fillPath()
    ctx.restoreGState()

    ctx.saveGState()
    ctx.addPath(squircle)
    ctx.clip()
    ctx.draw(cgSrc, in: tileRect)
    ctx.restoreGState()

    ctx.saveGState()
    ctx.addPath(squircle)
    ctx.setStrokeColor(CGColor(red: 1, green: 1, blue: 1, alpha: 0.28))
    ctx.setLineWidth(max(size * 0.010, 0.75))
    ctx.strokePath()
    ctx.restoreGState()

    let img = ctx.makeImage()!
    let rep = NSBitmapImageRep(cgImage: img)
    let data = rep.representation(using: .png, properties: [:])!
    try data.write(to: outDir.appendingPathComponent(item.name))
}
SWIFT

iconutil -c icns "$BUILD_TMP/AppIcon.iconset" -o "$BUILD_TMP/AppIcon.icns"

echo "==> [3/4] Assembling ${DIST_APP}..."
rm -rf "$DIST_APP"
mkdir -p "$DIST_APP/Contents/MacOS" "$DIST_APP/Contents/Resources"
cp "$BIN_PATH" "$DIST_APP/Contents/MacOS/$APP_NAME"
cp "$BUILD_TMP/AppIcon.icns" "$DIST_APP/Contents/Resources/AppIcon.icns"

cat > "$DIST_APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key>
    <string>zh_CN</string>
    <key>CFBundleDisplayName</key>
    <string>${DISPLAY_NAME}</string>
    <key>CFBundleExecutable</key>
    <string>${APP_NAME}</string>
    <key>CFBundleIconFile</key>
    <string>AppIcon</string>
    <key>CFBundleIdentifier</key>
    <string>${BUNDLE_ID}</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>CFBundleName</key>
    <string>${DISPLAY_NAME}</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>1.5.0</string>
    <key>CFBundleVersion</key>
    <string>7</string>
    <key>LSMinimumSystemVersion</key>
    <string>26.0</string>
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

echo "==> [4/4] Codesigning ${DIST_APP}..."
SIGN_ID="${SIGN_IDENTITY:-}"
if [ -z "$SIGN_ID" ]; then
  SIGN_ID="$(security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Developer ID Application:/{print $2; exit}')"
fi

find "$DIST_APP" -name "*.cstemp" -delete 2>/dev/null || true

if [ -n "$SIGN_ID" ] && [ "${SKIP_DEV_SIGN:-0}" != "1" ]; then
  echo "    Using Developer ID: $SIGN_ID (Hardened Runtime + Timestamp)"
  codesign --force --deep --options runtime --timestamp --sign "$SIGN_ID" "$DIST_APP"
else
  echo "    Using ad-hoc signature (set SIGN_IDENTITY to sign with your Apple Developer certificate)"
  codesign --force --deep --sign - "$DIST_APP"
fi

codesign --verify --deep --strict --verbose=2 "$DIST_APP"

if [ -n "${NOTARY_PROFILE:-}" ] && [ -n "$SIGN_ID" ]; then
  echo "==> [5/5] Submitting to Apple Notarization (profile: ${NOTARY_PROFILE}) & stapling..."
  NOTARY_ZIP="$BUILD_TMP/${APP_NAME}_notary.zip"
  rm -f "$NOTARY_ZIP"
  ditto -c -k --sequesterRsrc --keepParent "$DIST_APP" "$NOTARY_ZIP"
  xcrun notarytool submit "$NOTARY_ZIP" --keychain-profile "$NOTARY_PROFILE" --wait
  rm -f "$NOTARY_ZIP"
  xcrun stapler staple "$DIST_APP"
  xcrun stapler validate "$DIST_APP"
  spctl -a -vvv -t exec "$DIST_APP"
fi

echo "DONE -> $DIST_APP ($(du -sh "$DIST_APP" | awk '{print $1}'))"
