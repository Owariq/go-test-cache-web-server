FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/main .

RUN mkdir -p files

ENV PORT=8080
ENV FILES_DIR=./files
ENV ADMIN_TOKEN=admin_secret_token_123

EXPOSE 8080

CMD ["./main"]