FROM rust:alpine AS builder

WORKDIR /build
COPY . .
RUN cargo build --release

FROM scratch

WORKDIR /app
COPY --from=builder /build/target/release/jelka /app/jelka
ENTRYPOINT [ "/app/jelka" ]
