# Multi-stage build
FROM cgr.dev/chainguard/go:latest AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o biblioteca ./cmd/biblioteca

FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/biblioteca .
RUN mkdir -p results

ENTRYPOINT ["./biblioteca"]
CMD ["--mode", "concurrent", "--readers", "5", "--writers", "3", "--ops", "10000", "--tui"]
