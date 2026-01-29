#!/bin/bash
set -e

echo "Building RBAC shared library..."

export CGO_ENABLED=1

# Ensure module deps are correct (runs from repo root)
cd ..
go mod tidy

# Go back to ffi directory
cd ffi

# Build the shared library from THIS directory
go build -buildmode=c-shared -o authlib.so .

echo ""
echo "Build successful!"
echo "Generated:"
echo " - authlib.so"
echo " - authlib.h"
