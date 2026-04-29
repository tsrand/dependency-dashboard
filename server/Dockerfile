# Build stage
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /main ./cmd/

# Final stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /main .
COPY ./etc/config.yaml ./etc/config.yaml
COPY ./etc/dependencies.db ./etc/dependencies.db

CMD ["./main", "-config", "./etc/config.yaml"]
