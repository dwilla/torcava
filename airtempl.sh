#!/bin/bash

# Kill any existing processes
pkill -f "./tmp/proxy" 2>/dev/null || true
pkill -f "./tmp/main" 2>/dev/null || true
pkill -f "air" 2>/dev/null || true
pkill -f "tailwindcss" 2>/dev/null || true

echo "🎨 Starting Tailwind CSS watcher..."
# Start tailwind watch in background - watch both .templ source and generated _templ.go files
./tailwindcss -i input.css -o output.css --watch &
TAILWIND_PID=$!

echo "🔥 Starting Air (Go hot reload)..."
# Start air in background
air &
AIR_PID=$!

# Wait for air to build the binaries
echo "⏳ Waiting for initial build..."
sleep 5

echo "🔌 Starting proxy server..."
# Start proxy
./tmp/proxy &
PROXY_PID=$!

echo ""
echo "✅ All services running!"
echo "   - Tailwind CSS: watching for changes"
echo "   - Air: watching .go and .templ files"
echo "   - Proxy: http://localhost:8081"
echo ""
echo "Press Ctrl+C to stop all services"
echo ""

# Function to cleanup on exit
cleanup() {
    echo ""
    echo "🛑 Stopping all services..."
    kill $AIR_PID 2>/dev/null || true
    kill $PROXY_PID 2>/dev/null || true
    kill $TAILWIND_PID 2>/dev/null || true
    pkill -f "./tmp/proxy" 2>/dev/null || true
    pkill -f "./tmp/main" 2>/dev/null || true
    pkill -f "air" 2>/dev/null || true
    pkill -f "tailwindcss" 2>/dev/null || true
    echo "✅ All services stopped"
    exit 0
}

# Set trap to cleanup on Ctrl+C
trap cleanup SIGINT SIGTERM

# Wait for user to stop
wait
