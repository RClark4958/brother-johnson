# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build

# Install ca-certificates
RUN apk add --no-cache ca-certificates

# Set destination for COPY
WORKDIR /app

# Download any Go modules
COPY container_src/go.mod container_src/go.sum* ./
RUN go mod download

# Copy container source code
COPY container_src/*.go ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /server

FROM scratch

# Copy CA certificates for HTTPS requests
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary
COPY --from=build /server /server

EXPOSE 8080

# Run
CMD ["/server"]