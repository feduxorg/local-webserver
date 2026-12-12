# The build stage runs on the build machine and cross-compiles for the platform
# of the image. BuildKit sets the platform arguments.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
LABEL org.opencontainers.image.authors="dev <aet> fedux dot org"

RUN apk update \
    && apk upgrade \
    && apk add git gcc make g++

COPY . /build/local-webserver
WORKDIR /build/local-webserver

ARG TARGETOS
ARG TARGETARCH
RUN GOOS="$TARGETOS" GOARCH="$TARGETARCH" bin/build

####

FROM alpine:3.24

RUN apk update --no-cache \
    && apk upgrade --no-cache \
    && apk add tini \
    && mkdir /data

ARG TARGETOS
ARG TARGETARCH
COPY --from=build /build/local-webserver/dist/${TARGETOS}/${TARGETARCH}/lw /usr/local/bin/lw
RUN chmod +x /usr/local/bin/lw

# nobody: port 80 stays usable, Docker allows unprivileged processes to bind it.
USER 65534:65534

EXPOSE 80

ENTRYPOINT ["/sbin/tini", "--"]
CMD ["/usr/local/bin/lw", "--no-browser", "--interface=0.0.0.0", "--port=80", "--directory=/data"]
