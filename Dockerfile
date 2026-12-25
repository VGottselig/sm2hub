# Multi-arch image (linux/amd64, linux/arm64, linux/arm/v7), built from source.
#   docker build --build-arg VERSION=4.0.0 -t sm2uploader .
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
ARG VERSION=dev
ARG TARGETOS TARGETARCH TARGETVARIANT
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -buildvcs=false -ldflags="-w -s -X 'main.Version=${VERSION}'" \
    -o /out/sm2uploader $(ls *.go | grep -v _test.go)

FROM alpine:3
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/sm2uploader /usr/local/bin/sm2uploader
# /data keeps the printer token (hosts.yaml), the upload ledger and the G-code copies
ENV HOME=/data \
    OCTOPRINT=0.0.0.0:8844 \
    KNOWN_HOSTS=/data/hosts.yaml
WORKDIR /data
VOLUME /data
EXPOSE 8844
ENTRYPOINT ["/usr/local/bin/sm2uploader"]
