# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY backend/go.mod ./backend/go.mod
WORKDIR /src/backend
RUN go mod download
COPY backend/. .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/taskflow-api ./cmd/api

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -g '' appuser
COPY --from=builder /out/taskflow-api /app/taskflow-api
COPY --from=builder /src/backend/migrations /app/migrations
USER appuser
EXPOSE 8080
CMD ["/app/taskflow-api"]
