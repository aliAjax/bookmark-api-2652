FROM golang:1.23-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY . .

RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bookmark-api ./cmd/server

FROM alpine:3.20

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /out/bookmark-api /app/bookmark-api
RUN mkdir -p /app/data && chown -R app:app /app

USER app

ENV PORT=8080 \
    DB_PATH=/app/data/bookmark.db

EXPOSE 8080

CMD ["/app/bookmark-api"]
