# сборка
FROM rust:1-slim AS build
WORKDIR /build
COPY Cargo.toml ./
COPY src ./src
RUN cargo build --release

# запуск
FROM debian:bookworm-slim
RUN useradd --system --uid 10002 rs
COPY --from=build /build/target/release/rust-service /usr/local/bin/
USER rs
EXPOSE 8093
HEALTHCHECK --interval=10s --timeout=3s --start-period=3s --retries=3 CMD ["rust-service", "probe"]
ENTRYPOINT ["rust-service"]
