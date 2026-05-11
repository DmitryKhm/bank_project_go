FROM golang:1.23 AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o bank-api ./cmd

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/bank-api /app/bank-api
COPY .env.example /app/.env
EXPOSE 8080
CMD ["/app/bank-api"]
