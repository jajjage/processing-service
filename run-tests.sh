#!/bin/bash

# Script to run tests - delegates to make test
set -e

echo "Running tests via make test..."
make test