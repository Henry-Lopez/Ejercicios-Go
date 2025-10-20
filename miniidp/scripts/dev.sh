#!/bin/bash
set -e
echo "🔑 Starting Mini-IdP backend..."
go run ./cmd/idp &
PID=$!
echo "🌐 Starting Vite frontend..."
cd web && npm run dev
kill $PID
