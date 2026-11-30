# Used by GoReleaser (dockers_v2), which builds the binary with the web UI
# embedded and puts it in the context under the target platform.
# Build the image with `make snapshot`, not `docker build`.
FROM gcr.io/distroless/static-debian12:nonroot
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/go-feature-flag-studio /go-feature-flag-studio
EXPOSE 8080
ENTRYPOINT ["/go-feature-flag-studio"]
