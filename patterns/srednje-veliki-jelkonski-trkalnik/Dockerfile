FROM golang:latest AS builder
WORKDIR /app
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/storz .

FROM busybox:musl
WORKDIR /app
COPY --from=builder --chown=65532:65532 /app/storz /app/storz
USER 65532:65532
CMD ["/bin/sh", "-c", "exec /app/storz > /tmp/jelka"]
