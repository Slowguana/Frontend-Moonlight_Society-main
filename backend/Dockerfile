# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod and sum files to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init -g main.go

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main .

# Stage 2: Create a minimal production image
FROM alpine:3.18

WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/firebase.json .
# COPY --from=builder /app/gcloud.json .

COPY --from=builder /app/docs ./docs

# Expose the port your application listens on
EXPOSE 8080

# Run the binary
CMD ["/app/main"]
