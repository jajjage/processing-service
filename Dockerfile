FROM mcr.microsoft.com/devcontainers/go:dev-1.24-bookworm AS builder

# The base image creates a non-root user 'vscode' with sudo access.
# Configure Go environment for the vscode user to install tools in the home directory.
ENV GOPATH=/home/vscode/go
ENV PATH=$GOPATH/bin:$PATH


# Set the user back to vscode for the running container.
USER vscode

# # Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download dependencies (this layer will be cached if go.mod/go.sum don't change)
RUN go mod download

# Copy source code
COPY . .

# Build the processor binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o processor ./main.go

# Final stage
FROM alpine:latest
# Install CA certificates and wget for health check
RUN apk --no-cache add ca-certificates wget

# Create a non-root user
RUN addgroup -g 1000 processor && \
    adduser -u 1000 -G processor -D processor

# Set working directory
WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder --chown=processor:processor /app/processor .

# Create directory for uploads and set permissions
RUN mkdir -p /app/uploads && \
    chown -R processor:processor /app/uploads

# Switch to non-root user
USER processor

# Expose metrics port (if you add metrics endpoint later)
EXPOSE 9090

# Command to run the processor with air
CMD ["./processor"]