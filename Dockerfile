# Used by GoReleaser (dockers_v2), which builds the binary with the web UI
# embedded and puts it in the context under the target platform.
# Build the image with `make snapshot`, not `docker build`.
FROM gcr.io/distroless/static-debian12:nonroot
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/goff-studio /goff-studio
EXPOSE 8080
ENTRYPOINT ["/goff-studio"]
