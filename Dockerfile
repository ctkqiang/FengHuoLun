FROM golang:1.25-alpine AS builder

RUN apk add --no-cache build-base

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o main ./cmd/main.go

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata libc6-compat

WORKDIR /app

COPY --from=builder /app/main .

COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static
COPY --from=builder /app/internal/config/configs.yaml ./internal/config/configs.yaml

RUN mkdir -p database

ENV GIN_MODE=release

EXPOSE 8080

CMD ["./main"]
