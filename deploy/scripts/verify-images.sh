#!/bin/sh
# Checks with cosign that each image the stack pulls was signed by this repository's release.yml (or IMAGE_KEY), for
# configure and `mise run up` before they start it and for doctor. Exits 1 on any failure. Images built from this
# checkout (deploy/compose/build.yaml in COMPOSE_FILE) have no signature to check.
set -u
cd "$(dirname "$0")/../.."

get() { sed -n "s/^$1=//p" .env 2>/dev/null | head -n 1; }
ok() { echo "  ok    $*"; }
bad() { echo "  FAIL  $*" && failed=1; }
failed=0

repo="$(get IMAGE_REPO)"
version="$(get BROKER_VERSION)"
case ":$(get COMPOSE_FILE):" in
  *:deploy/compose/build.yaml:*)
    ok "images built from this checkout (deploy/compose/build.yaml): not a signed release"
    exit 0
    ;;
esac
if [ -z "$repo" ] || [ -z "$version" ] || [ "$version" = dev ]; then
  bad "IMAGE_REPO and BROKER_VERSION name no release (BROKER_VERSION=${version:-}): run mise run configure"
  exit 1
fi

names="broker web"
case ",$(get COMPOSE_PROFILES)," in *,backup,*) names="$names backup" ;; esac

if [ -n "$(get IMAGE_KEY)" ]; then
  set -- --key "$(get IMAGE_KEY)"
  who="the key $(get IMAGE_KEY)"
else
  signer="$(get IMAGE_SIGNER)"
  if [ -z "$signer" ]; then
    # ghcr.io/<owner>/<repo> is published by that repository's release.yml, from main only.
    path="$(echo "$repo" | sed -n 's#^ghcr\.io/\([^/]*/[^/]*\)$#\1#p')"
    [ -n "$path" ] || {
      bad "$repo is not ghcr.io/<owner>/<repo>: set IMAGE_SIGNER (the identity that signs its images) or IMAGE_KEY in .env"
      exit 1
    }
    signer="(?i)^https://github\\.com/$(echo "$path" | sed 's/\./\\./g')/\\.github/workflows/release\\.yml@refs/heads/main\$"
  fi
  set -- --certificate-identity-regexp "$signer" --certificate-oidc-issuer https://token.actions.githubusercontent.com
  who="$signer"
fi
command -v cosign >/dev/null || {
  bad "cosign is missing: run this through mise (mise run doctor, configure or up), which installs the pinned one"
  exit 1
}

err="$(mktemp)"
trap 'rm -f "$err"' EXIT
for name in $names; do
  image="$repo/$name:$version"
  if cosign verify "$@" "$image" >/dev/null 2>"$err"; then
    ok "$image is signed by $who"
  else
    bad "$image: no signature from $who ($(grep . "$err" | tail -n 1))"
  fi
done
exit $failed
