FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o maestro-serve ./cmd/serve
RUN go build -o maestro-agent ./cmd/agent

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/maestro-serve .
COPY --from=builder /app/maestro-agent .
EXPOSE 8080
CMD ["./maestro-serve"]
