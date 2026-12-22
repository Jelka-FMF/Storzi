FROM rust:slim AS builder

WORKDIR /build
COPY . .
RUN rustup target add x86_64-unknown-linux-musl
RUN cargo build --release --target x86_64-unknown-linux-musl

FROM scratch

WORKDIR /run
COPY --from=builder /build/target/x86_64-unknown-linux-musl/release/jelka-rs /run/jelka-rs
ENTRYPOINT [ "/run/jelka-rs" ]
