# Use a modern Go toolchain (>= 1.23). 1.25.3 is fine.
ARG GO_VERSION=1.25.3
FROM golang:${GO_VERSION} AS build

WORKDIR /src

# Better layer caching: copy mod files first
COPY go.mod go.sum ./
RUN go mod download

# Then copy the rest
COPY . .

# Build static linux binaries
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/worker ./cmd/worker

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /out/* /app/
ENTRYPOINT ["/app/api"]
