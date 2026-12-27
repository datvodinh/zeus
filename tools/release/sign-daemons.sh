#!/bin/sh
# Signs the daemons of a released version (the newest, or the one named) with the offline key and uploads release.json
# and its signature to that version's GitHub release, where every broker of the version fetches them.
# RELEASE_SIGNING_KEY is the key file from `release keygen`; it is read here and sent nowhere.
set -eu
root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

die() { echo "release:sign: $*" >&2 && exit 1; }

key="${RELEASE_SIGNING_KEY:-}"
[ -n "$key" ] || die "set RELEASE_SIGNING_KEY to the offline key file"
[ -f "$key" ] || die "no key file at $key"
key="$(cd "$(dirname "$key")" && pwd)/$(basename "$key")"
version="${1:-}"
[ -n "$version" ] || version="$(gh release view --json tagName --jq .tagName)"
version="${version#v}"
echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || die "$version is not a version like 1.2.0"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
gh release download "v$version" --dir "$work" --pattern 'daemon-*' --pattern checksums.txt
# The key vouches for what the release built, so a download that is not that is never signed.
if command -v sha256sum >/dev/null; then sum="sha256sum"; else sum="shasum -a 256"; fi
(cd "$work" && $sum -c checksums.txt >/dev/null) || die "the daemons of v$version do not match their checksums.txt"
(cd worker/daemon && go run ./cmd/release sign -key "$key" -version "$version" "$work")
gh release upload "v$version" "$work/release.json" "$work/release.json.sig" --clobber
echo "release:sign: brokers on $version fetch it within 5 minutes and update their workers"
