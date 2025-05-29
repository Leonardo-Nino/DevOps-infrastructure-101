FROM golang:1.23.4-alpine3 as builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Use a smaller base image
FROM alpine:latest

#Install necessary packages
RUN apk --no-cache add ca-certificates

# Copy the binary from the builder stage
COPY --from=builder /app/server /app/server

# Expose the port 
EXPOSE 8080

#run command
CMD ["/app/server"]




