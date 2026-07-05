package service

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// The Service Container (Sethji's Desk)
type tripService struct {
	database domain.TripRepository
}

// Opening the shop: Hires Sethji and assigns him a database (Chotu)
func NewTripService(injectedDatabase domain.TripRepository) *tripService {
	return &tripService{
		database: injectedDatabase,
	}
}

// The core business logic: Processing the customer's request
func (service *tripService) CreateTrip(
	appContext context.Context,
	customerRideRequest *domain.RideFareModel,
) (*domain.TripModel, error) {

	// Prep the final package (Sethji packing the box)
	newTripRecord := &domain.TripModel{
		ID:       primitive.NewObjectID(),
		UserID:   customerRideRequest.UserID,
		Status:   "pending",
		RideFare: customerRideRequest,
	}

	// Hand it to the database to be saved!
	return service.database.CreateTrip(appContext, newTripRecord)
}
