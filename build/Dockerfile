# ===== 1) build =====
FROM cgr.dev/chainguard/go:latest AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o urus-dustmeter ./main.go

# ===== 2) runtime =====
FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /app

COPY --from=builder /app/urus-dustmeter /usr/local/bin/urus-dustmeter

ENV PORT=64623
# В контейнере браузера нет — не пытаемся его запускать
ENV NO_BROWSER=1
EXPOSE 64623

USER nonroot
ENTRYPOINT ["/usr/local/bin/urus-dustmeter"]
