FROM golang AS builder
WORKDIR /app
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/storz .

FROM scratch
WORKDIR /app
COPY --from=builder /app/storz /app/storz
USER 666:666
ENV STORZ_OUTPUT=/tmp/jelka
ENTRYPOINT ["/app/storz"]
