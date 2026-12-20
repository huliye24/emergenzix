# Docker isolated test environment for the Go platform.
# Build context: platform/
# Run from the platform/ directory:
#   docker build -f docker/Dockerfile -t emx-platform-test:local .
#   docker run --rm --network none --read-only --tmpfs /tmp:rw,size=512m \
#     --cap-drop ALL --user 65534:65534 emx-platform-test:local \
#     go test ./... && go test ./historical -run TestRunRisingMarketProducesTrades -v

FROM golang:1.22-bookworm

WORKDIR /src
COPY core /src/core
WORKDIR /src/core
ENV GOCACHE=/tmp/gocache
ENV GOMODCACHE=/tmp/gomodcache
ENV GOFLAGS=-mod=readonly

# Compile and run the complete Go core test suite, then the historical
# backtest smoke test. These tests use synthetic data and need no network,
# exchange credentials, live API keys, or GPU access.
RUN go test ./... && \
    go test ./historical -run TestRunRisingMarketProducesTrades -v && \
    go vet ./...
