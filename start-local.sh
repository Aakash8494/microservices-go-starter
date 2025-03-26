#!/bin/bash

# Exit script if any command fails
set -e

echo "Starting ride-sharing microservices locally..."

# Start each service in the background (&)
go run ./services/api-gateway &
GATEWAY_PID=$!

go run ./services/trip-service/cmd &
TRIP_PID=$!

# Add other services as needed...

echo "All services started! Press Ctrl+C to stop them."

# Trap Ctrl+C (SIGINT) and kill all background processes
trap "echo 'Shutting down services...'; kill $GATEWAY_PID $TRIP_PID ; exit" SIGINT SIGTERM

# Keep script running to listen for Ctrl+C
wait