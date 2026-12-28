FROM golang:1.27.1-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY ["cmd", "./cmd"]
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/yomi ./cmd/yomi

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/yomi /usr/local/bin/yomi
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/yomi"]
