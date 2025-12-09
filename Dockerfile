FROM golang:1.24.3-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app


# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

RUN find . -name "main.go" -type f | head -1
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main 


FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/main .

# Expose the port the application listens on (e.g., 8080)
EXPOSE 8080 

# Define the command to run the application
CMD ["/app/main"]