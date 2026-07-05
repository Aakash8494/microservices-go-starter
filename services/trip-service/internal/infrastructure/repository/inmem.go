package repository

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
)

// 1. The Godown (The Database Container)
type temporaryMemoryDatabase struct {
	savedTripsTable     map[string]*domain.TripModel
	savedRideFaresTable map[string]*domain.RideFareModel
}

// 2. Setting up the Godown for the day
func NewTemporaryMemoryDatabase() *temporaryMemoryDatabase {
	return &temporaryMemoryDatabase{
		// 'make()' just creates a blank notebook for us to write in
		savedTripsTable:     make(map[string]*domain.TripModel),
		savedRideFaresTable: make(map[string]*domain.RideFareModel),
	}
}

// 3. The Action: Storing the Box!
// Make this function a method of the 'temporaryMemoryDatabase' struct, so it can access the database's internal state (the savedTripsTable map)
func (database *temporaryMemoryDatabase) CreateTrip(
	appContext context.Context,
	finalTripRecord *domain.TripModel,
) (*domain.TripModel, error) {

	// Convert the unique MongoDB ID into a readable string (Hex)
	stringID := finalTripRecord.ID.Hex()

	// Save the Trip Record onto the shelf (inside the map), using the ID as the label
	database.savedTripsTable[stringID] = finalTripRecord

	// Hand the exact same record back, letting the system know there were no errors (nil)
	return finalTripRecord, nil
}
