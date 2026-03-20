FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY src ./src
RUN go build -o /assistant-bff ./src

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /assistant-bff /usr/local/bin/assistant-bff

EXPOSE 8080

CMD ["assistant-bff"]
