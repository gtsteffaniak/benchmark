# Pinned Rust 1.101.0 toolchain image for derived benchmark runs.
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl build-essential pkg-config libssl-dev \
 && rm -rf /var/lib/apt/lists/*

ENV RUSTUP_HOME=/usr/local/rustup CARGO_HOME=/usr/local/cargo
ENV PATH=/usr/local/cargo/bin:$PATH

RUN curl -fsSL https://static.rust-lang.org/rustup/dist/x86_64-unknown-linux-gnu/rustup-init \
    -o /tmp/rustup-init \
 && chmod +x /tmp/rustup-init \
 && /tmp/rustup-init -y --default-toolchain none --profile minimal \
 && rm /tmp/rustup-init \
 && rustup toolchain install 1.101.0-x86_64-unknown-linux-gnu --profile minimal \
 && rustup default 1.101.0-x86_64-unknown-linux-gnu \
 && rustc --version && cargo --version

WORKDIR /work
ENTRYPOINT ["/bin/bash", "-lc"]