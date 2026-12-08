# The release image: the linux binary of the release archive on a distroless base, for CI jobs.
# Built by scripts/push-image.sh from a context that holds linux/<arch>/wink, so the image carries the very
# binary of the signed archive. Nothing is compiled here.
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
ARG TARGETARCH
COPY linux/${TARGETARCH}/wink /usr/local/bin/wink
ENTRYPOINT ["/usr/local/bin/wink"]
