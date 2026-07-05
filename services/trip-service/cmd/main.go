package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
)

func main() {
	fmt.Println("--- Starting Application ---")

	// 1. The Application Context (The Stopwatch/Tracker)
	appContext := context.Background()
	fmt.Printf("[1] Context created: %+v\n", appContext)

	// 2. The Database Connection
	memoryDatabase := repository.NewTemporaryMemoryDatabase()
	fmt.Printf("[2] Database initialized: %+v\n", memoryDatabase)

	// 3. The Business Logic Layer (Wired up to the Database)
	tripService := service.NewTripService(memoryDatabase)
	fmt.Printf("[3] Service initialized with database: %+v\n", tripService)

	// 4. The Incoming Customer Data
	customerRideRequest := &domain.RideFareModel{
		UserID: "42",
	}
	fmt.Printf("[4] Ride Request created: %+v\n", customerRideRequest)

	// 5. Processing the Request
	fmt.Println("[5] Executing CreateTrip...")
	finalTripRecord, err := tripService.CreateTrip(appContext, customerRideRequest)
	fmt.Printf("[111111] Context created: %+v\n", appContext)

	if err != nil {
		fmt.Printf("[ERROR] CreateTrip failed: %v\n", err)
		log.Println(err)
		return
	}

	fmt.Printf("[6] CreateTrip successful! Final Trip object: %+v\n", finalTripRecord)

	fmt.Println("--- Entering keep-alive loop ---")
	// Keep the program open so we can read the terminal
	for {
		time.Sleep(time.Second)
	}
}
