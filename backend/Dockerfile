FROM golang:alpine

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git
RUN go install github.com/air-verse/air@latest

# Copy go mod files
COPY go.mod go.sum* ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o main .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]

