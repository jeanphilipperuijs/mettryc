FROM --platform=$BUILDPLATFORM golang:1.27.3-trixie AS builder

WORKDIR /app

COPY ./go.* /app/
COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -o /app/mettryc ./cmd/mettryc

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/mettryc /usr/bin/mettryc
ENTRYPOINT ["/usr/bin/mettryc"]
