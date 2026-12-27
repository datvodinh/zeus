#!/bin/sh
# The stack's images at $VERSION as $IMAGE_REPO/<name>:$VERSION: the broker with ko, the rest from their Dockerfiles
# (IMAGE_NAMES picks some), built side by side. Loaded into this computer's Docker; PUSH=1 pushes two platforms, then signs each digest
# with cosign (keyless in release.yml, or COSIGN_KEY) and attests its syft SBOM. Prints `<name> <image>` for each.
set -eu
root="$(cd "$(dirname "$0")/../.." && pwd)"

again="$root/tools/release/again.sh"
say() { echo "images: $*" >&2; }
die() { echo "images: $*" >&2 && exit 1; }

[ -n "${VERSION:-}" ] || die "set VERSION, e.g. 1.2.0"
[ -n "${IMAGE_REPO:-}" ] || die "set IMAGE_REPO, e.g. ghcr.io/owner/repo"
names="${IMAGE_NAMES:-broker web backup}"
push="${PUSH:-}"
for name in $names; do
  case "$name" in
    broker) ;;
    *) [ -f "$root/deploy/docker/$name.Dockerfile" ] || die "no image named $name (deploy/docker/$name.Dockerfile)" ;;
  esac
done
# A stack pins the pushed tag, so only a release version is ever pushed: never dev or a snapshot.
if [ -n "$push" ] && ! echo "$VERSION" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
  die "PUSH needs a release version like 1.2.0, not $VERSION"
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export VERSION RELEASE_KEY="${RELEASE_KEY:-}" RELEASE_URL="${RELEASE_URL:-}" KO_CONFIG_PATH="$root/deploy/docker/broker.ko.yaml"

broker() {
  if [ -n "$push" ]; then
    (cd "$root/broker" && KO_DOCKER_REPO="$IMAGE_REPO/broker" ko build --bare --sbom=none --tags "$VERSION" \
      --platform=linux/amd64,linux/arm64 --image-refs "$work/broker.ref" ./cmd/broker >/dev/null)
    sed -n '1s/.*@//p' "$work/broker.ref"
  else
    (cd "$root/broker" && KO_DOCKER_REPO="$IMAGE_REPO/broker" ko build --bare --sbom=none --tags "$VERSION" \
      --platform="linux/$(docker version --format '{{.Server.Arch}}')" --push=false --tarball "$work/broker.tar" \
      ./cmd/broker >/dev/null)
    docker load -i "$work/broker.tar" >/dev/null
  fi
}

dockerfile() {
  if [ -n "$push" ]; then
    docker buildx build --builder images --platform linux/amd64,linux/arm64 -f "$root/deploy/docker/$1.Dockerfile" \
      -t "$IMAGE_REPO/$1:$VERSION" --push --metadata-file "$work/$1.json" "$root" >&2
    tr -d ' \n' <"$work/$1.json" | sed -n 's/.*"containerimage.digest":"\(sha256:[0-9a-f]*\)".*/\1/p'
  else
    docker build -f "$root/deploy/docker/$1.Dockerfile" -t "$IMAGE_REPO/$1:$VERSION" "$root" >&2
  fi
}

sign() {
  ref="$1" && set --
  [ -z "${COSIGN_KEY:-}" ] || set -- --key "$COSIGN_KEY"
  "$again" cosign sign --yes "$@" "$ref" >&2
  "$again" syft scan "registry:$ref" -o "spdx-json=$work/sbom.json" >&2
  "$again" cosign attest --yes "$@" --type spdxjson --predicate "$work/sbom.json" "$ref" >&2
}

# Several platforms in one push need a builder of the docker-container kind: made once, before the builds share it.
case " $names " in
  " broker ") ;;
  *) [ -z "$push" ] || docker buildx inspect images >/dev/null 2>&1 || docker buildx create --name images --driver docker-container >/dev/null ;;
esac

# The images build side by side: one after another, the web image waited for the broker's two platforms.
for name in $names; do
  say "building $name at $VERSION${push:+, for linux/amd64 and linux/arm64}"
  if [ "$name" = broker ]; then broker; else dockerfile "$name"; fi >"$work/$name.digest" 2>"$work/$name.log" &
  eval "pid_$name=$!"
done
failed=""
for name in $names; do
  eval "pid=\$pid_$name"
  wait "$pid" || failed="$failed $name"
  cat "$work/$name.log" >&2
done
[ -z "$failed" ] || die "the build failed:$failed"

# Signing stays one image at a time, so a signature that fails stops the release before any later image is signed.
for name in $names; do
  if [ -z "$push" ]; then
    echo "$name $IMAGE_REPO/$name:$VERSION"
    continue
  fi
  digest="$(cat "$work/$name.digest")"
  case "$digest" in sha256:*) ;; *) die "the push of $name gave no digest" ;; esac
  ref="$IMAGE_REPO/$name@$digest"
  sign "$ref"
  echo "$name $ref"
done
