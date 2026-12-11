#!/usr/bin/env bash
# The Mac app for people outside the App Store: a Developer ID signed, notarized and stapled app in a signed,
# notarized and stapled DMG (release.yml, apple job; docs/product/apps.md). Steps: build, notarize <file>,
# dmg <App.app> <out.dmg>, all (the three, then Gatekeeper's own check). Never opens the app or takes the screen.
set -euo pipefail
export LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8
cd "$(dirname "$0")/../.."

say() { echo "mac-release: $*" >&2; }
die() { say "$*" && exit 1; }
field() { sed -n "s/^ *\"$1\": *\"\([^\"]*\)\".*/\1/p" product.json | head -n 1; }
need() { for v in "$@"; do [ -n "${!v:-}" ] || die "set $v (release.yml passes it from the repository secrets)"; done; }

out="${OUT_DIR:-apps/apple/dist}"
identity="${SIGN_IDENTITY:-Developer ID Application}"

# The Release app for Apple silicon (the core has one Mac slice), signed with the Developer ID in the keychain named
# by KEYCHAIN, with the hardened runtime notarization asks for.
build() {
  need APPLE_TEAM_ID
  [ -d apps/apple/Shared/CoreFFI.xcframework ] || mise run //apps/apple:core
  (cd apps/apple && mise exec -- tuist install && mise exec -- tuist generate --no-open)
  local work="$out/build"
  rm -rf "$work" && mkdir -p "$work"
  set -- CODE_SIGN_STYLE=Manual "CODE_SIGN_IDENTITY=$identity" "DEVELOPMENT_TEAM=$APPLE_TEAM_ID" \
    PROVISIONING_PROFILE_SPECIFIER= ENABLE_HARDENED_RUNTIME=YES "OTHER_CODE_SIGN_FLAGS=--timestamp${KEYCHAIN:+ --keychain $KEYCHAIN}"
  xcodebuild archive -workspace apps/apple/App.xcworkspace -scheme AppMac -configuration Release \
    -destination "generic/platform=macOS" ARCHS=arm64 -archivePath "$work/App.xcarchive" "$@" >"$work/archive.log" 2>&1 ||
    { grep -E 'error: ' "$work/archive.log" | sort -u | head -n 40; die "the archive failed ($work/archive.log)"; }
  cat >"$work/export.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>method</key><string>developer-id</string>
  <key>signingStyle</key><string>manual</string>
  <key>signingCertificate</key><string>$identity</string>
  <key>teamID</key><string>$APPLE_TEAM_ID</string>
</dict></plist>
PLIST
  xcodebuild -exportArchive -archivePath "$work/App.xcarchive" -exportOptionsPlist "$work/export.plist" \
    -exportPath "$work/export" >>"$work/archive.log" 2>&1 || die "the export failed ($work/archive.log)"
  codesign --verify --deep --strict "$work/export/App.app"
  echo "$work/export/App.app"
}

# Sends an app or a DMG to Apple's notary service with the App Store Connect key, waits, and staples the ticket.
notarize() {
  need ASC_KEY_PATH ASC_KEY_ID ASC_ISSUER_ID
  local file="$1" upload="$1"
  [ -e "$file" ] || die "nothing to notarize at $file"
  if [ -d "$file" ]; then
    upload="$(mktemp -d)/$(basename "$file").zip"
    ditto -c -k --keepParent "$file" "$upload"
  fi
  local result
  result="$(xcrun notarytool submit "$upload" --key "$ASC_KEY_PATH" --key-id "$ASC_KEY_ID" --issuer "$ASC_ISSUER_ID" \
    --wait --timeout 30m)" || true
  echo "$result" >&2
  grep -q 'status: Accepted' <<<"$result" || die "the notary service did not accept $file"
  xcrun stapler staple "$file" >&2
}

# The app beside a link to Applications in a compressed DMG; signed when SIGN_IDENTITY names a certificate.
dmg() {
  local app="$1" dest="$2" stage
  [ -d "$app" ] || die "no app at $app"
  stage="$(mktemp -d)"
  ditto "$app" "$stage/$(field displayName).app"
  ln -s /Applications "$stage/Applications"
  mkdir -p "$(dirname "$dest")"
  hdiutil create -volname "$(field displayName)" -srcfolder "$stage" -fs HFS+ -format UDZO -ov "$dest" >&2
  rm -rf "$stage"
  if [ -n "${SIGN_IDENTITY+set}" ] && [ -z "$SIGN_IDENTITY" ]; then
    say "not signed: SIGN_IDENTITY is empty"
  else
    codesign --sign "$identity" --timestamp ${KEYCHAIN:+--keychain "$KEYCHAIN"} "$dest"
  fi
  echo "$dest"
}

case "${1:-}" in
  build) build ;;
  notarize) notarize "${2:?notarize <App.app or file.dmg>}" ;;
  dmg) dmg "${2:?dmg <App.app> <out.dmg>}" "${3:?dmg <App.app> <out.dmg>}" ;;
  all)
    need APPLE_TEAM_ID ASC_KEY_PATH ASC_KEY_ID ASC_ISSUER_ID
    app="$(build)"
    notarize "$app"
    file="$out/$(field displayName)-${VERSION:-dev}.dmg"
    dmg "$app" "$file" >/dev/null
    notarize "$file"
    spctl -a -t exec -vv "$app" >&2
    spctl -a -t open --context context:primary-signature -v "$file" >&2
    echo "$file"
    ;;
  *) die "usage: mac-release.sh build | notarize <file> | dmg <App.app> <out.dmg> | all" ;;
esac
