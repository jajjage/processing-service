#!/bin/bash

# Exit on error
set -e

# Start test containers
echo "Starting test containers..."
docker-compose -f docker-compose.test.yml up -d

# Wait for containers to be healthy
echo "Waiting for containers to be ready..."
attempts=0
max_attempts=30
until docker-compose -f docker-compose.test.yml ps | grep "healthy" | wc -l | grep -q 2 || [ $attempts -eq $max_attempts ]; do
    attempts=$((attempts+1))
    sleep 1
    echo "Waiting for containers to be healthy... Attempt $attempts/$max_attempts"
done

if [ $attempts -eq $max_attempts ]; then
    echo "Containers failed to become healthy"
    docker-compose -f docker-compose.test.yml logs
    docker-compose -f docker-compose.test.yml down
    exit 1
fi

echo "Containers are ready"

# Run tests
echo "Running tests..."
export TEST_DB_HOST=localhost
export TEST_DB_PORT=5432
export TEST_DB_USER=user
export TEST_DB_PASSWORD=password
export TEST_DB_NAME=test_db
export TEST_DB_SSL_MODE=disable
export TEST_REDIS_URL=redis://localhost:6379

# Run tests with coverage
go test -v -cover ./...

# Cleanup
echo "Cleaning up..."
docker-compose -f docker-compose.test.yml down