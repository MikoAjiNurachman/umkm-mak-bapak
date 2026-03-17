#!/bin/bash

# UMKM-ERP Runner Script
# Usage: ./run.sh          -> Run both backend and frontend
#        ./run.sh backend  -> Run backend only
#        ./run.sh frontend -> Run frontend only
#        ./run.sh stop     -> Stop all services

BACKEND_DIR="backend"
FRONTEND_DIR="frontend"
BACKEND_PORT=8080
FRONTEND_PORT=3000

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

kill_port() {
    local port=$1
    local pid=$(lsof -ti:$port 2>/dev/null)
    if [ -n "$pid" ]; then
        kill -9 $pid 2>/dev/null
        print_status "Killed process on port $port (PID: $pid)"
    fi
}

run_backend() {
    print_status "Starting Backend (Go) on port $BACKEND_PORT..."
    cd "$BACKEND_DIR" || exit
    go run main.go seed.go &
    BACKEND_PID=$!
    cd ..
    print_status "Backend started (PID: $BACKEND_PID)"
}

run_frontend() {
    print_status "Starting Frontend (Next.js) on port $FRONTEND_PORT..."
    cd "$FRONTEND_DIR" || exit
    npm run dev &
    FRONTEND_PID=$!
    cd ..
    print_status "Frontend started (PID: $FRONTEND_PID)"
}

stop_all() {
    print_status "Stopping all services..."
    kill_port $BACKEND_PORT
    kill_port $FRONTEND_PORT
    print_status "All services stopped"
}

# Main logic
case "${1:-all}" in
    backend)
        stop_all
        sleep 1
        run_backend
        print_status "Backend running at http://localhost:$BACKEND_PORT"
        ;;
    frontend)
        stop_all
        sleep 1
        run_frontend
        print_status "Frontend running at http://localhost:$FRONTEND_PORT"
        ;;
    stop)
        stop_all
        ;;
    all|*)
        stop_all
        sleep 1
        run_backend
        sleep 2
        run_frontend
        echo ""
        print_status "===================================="
        print_status "UMKM-ERP is running!"
        print_status "Backend:  http://localhost:$BACKEND_PORT"
        print_status "Frontend: http://localhost:$FRONTEND_PORT"
        print_status "===================================="
        print_warning "Press Ctrl+C to stop both services"
        ;;
esac

# Wait for all background processes
wait
