FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -o /bin/booking-api ./cmd/app

FROM alpine:3.22
WORKDIR /app
RUN apk add --no-cache curl
COPY --from=builder /bin/booking-api /usr/local/bin/booking-api
EXPOSE 8080
CMD ["booking-api"]

