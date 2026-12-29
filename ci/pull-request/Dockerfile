# The image pull request builds run in (see README.md in this folder).
FROM golang:1.27-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS go
FROM ubuntu:26.04@sha256:a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd
# What the script tests use. Without git-cliff the release tests would be skipped.
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends build-essential git curl ca-certificates zip unzip jq ruby npm && rm -rf /var/lib/apt/lists/*
RUN npm install -g git-cliff@2.14.2
COPY --from=go /usr/local/go /usr/local/go
# A new volume mounted on /cache takes over this owner.
RUN useradd -m ci && mkdir -p /cache /work && chown ci:ci /cache /work
USER ci
# Only downloaded modules are shared between builds, never what a build compiled.
ENV PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local GOMODCACHE=/cache/mod GOFLAGS=-modcacherw
WORKDIR /work
