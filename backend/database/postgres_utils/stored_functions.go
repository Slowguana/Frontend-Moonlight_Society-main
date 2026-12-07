package postgresutils

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/api/models"
	"backend/api/models/request"
)

func GetArtistsByEvent(db *gorm.DB, artists *[]models.Artist, eventId uuid.UUID) error {
	rawSQL := "SELECT * FROM get_artists_by_event(?)"

	result := db.Raw(rawSQL, eventId).Scan(&models.Artist{})

	if result.Error != nil {
		return result.Error
	}

	return nil
}

// ReserveTickets calls the reserve_tickets PostgreSQL function to reserve a specified quantity of tickets.
// It takes the type of ticket ID, user ID, and the quantity of tickets to reserve.
// It returns a slice of ReservationResult, with each element representing a single reserved ticket, or an error if the reservation fails.
func ReserveTickets(
	db *gorm.DB,
	typeOfTicketId uuid.UUID,
	userId uuid.UUID,
	quantity int,
) ([]request.ReservationResult, error) {
	var reservations []request.ReservationResult
	rawSQL := "SELECT * FROM reserve_tickets(?, ?, ?)"

	// Execute the raw SQL query, passing in the required arguments.
	// The results are scanned into the reservations slice.
	result := db.Raw(rawSQL, typeOfTicketId, userId, quantity).Scan(&reservations)

	if result.Error != nil {
		return nil, result.Error
	}

	return reservations, nil
}
