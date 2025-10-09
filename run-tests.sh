#!/bin/bash

# Script to run tests - delegates to make test
set -e

echo "Running tests via make test..."
echo "Environment variables:"
echo "  DB_HOST: $DB_HOST"
echo "  DB_USER: $DB_USER"
echo "  DB_NAME: $DB_NAME"
echo "  DB_PORT: $DB_PORT"
echo "  REDIS_URL: $REDIS_URL"

make test