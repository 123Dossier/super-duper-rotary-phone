#!/bin/bash

# Start backend server in background
echo "Starting backend server..."
cd backend && go run cmd/server/main.go &
BACKEND_PID=$!

# Wait for backend to start
sleep 2

# Start frontend dev server
echo "Starting frontend dev server..."
cd frontend && npm run dev

# Cleanup on exit
trap "kill $BACKEND_PID 2>/dev/null" EXIT
