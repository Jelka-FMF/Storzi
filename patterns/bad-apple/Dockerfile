FROM haskell:9.8 AS build
WORKDIR /build
COPY main.hs .
RUN ghc -O2 -o pattern main.hs

FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends libgmp10 \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY frames.raw .
COPY --from=build /build/pattern /usr/local/bin/pattern

# /tmp/jelka is mounted by the runner; redirect stdout into it
CMD ["sh", "-c", "exec pattern > /tmp/jelka"]
