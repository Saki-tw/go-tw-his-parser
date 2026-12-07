FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./
# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
WORKDIR /app/cmd/web
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/his-parser-web .

# Final stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/his-parser-web .
# Copy static files (HTML template is expected relative to execution or configured)
# Assuming the app serves static files or templates
COPY cmd/web/index.html ./cmd/web/index.html
COPY static ./static

EXPOSE 8080

CMD ["./his-parser-web"]
