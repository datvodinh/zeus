# What some checks need from the system and a computer may not have (docs/engineering/ci.md, Before a push): the
# WebKitGTK libraries the Linux shell links, and bubblewrap where a privileged container lets it make a sandbox.
# The pinned tools are not in it: tools/verify/container.sh mounts the computer's own.
FROM ubuntu:24.04
RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    bubblewrap build-essential ca-certificates curl file git iproute2 libappindicator3-dev librsvg2-dev \
    libwebkit2gtk-4.1-dev openssl patchelf pkg-config python3 xdg-utils \
  && rm -rf /var/lib/apt/lists/*
