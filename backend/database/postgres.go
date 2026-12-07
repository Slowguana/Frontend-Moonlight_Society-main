package database

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	postgresutils "backend/api/database/postgres_utils"
	"backend/api/models"
	"backend/api/utils"
)

func InitializeDB(config utils.PostgresConfig) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		config.Host, config.Username, config.Password, config.DB, config.Port, config.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to the database")
	}

	log.Debug().Msg("Database connection pool initialized.")

	return db
}

func InitializeSettings(db *gorm.DB) error {
	keys := models.GetSettingsDb()

	defaultSettings := []models.Settings{
		{Key: keys.Description, Value: "Default description setting"},
		// Add other default settings here, e.g.:
		// {Key: "SITE_NAME", Value: "My Awesome Site"},
		// {Key: "ITEMS_PER_PAGE", Value: "10"},
	}

	for _, setting := range defaultSettings {
		// Use FirstOrCreate to find a record by Key, or create it if not found.
		// We use a temporary variable for the result because FirstOrCreate populates it.
		var existing models.Settings
		result := db.Where(models.Settings{Key: setting.Key}).FirstOrCreate(&existing, setting)
		if result.Error != nil {
			return result.Error // Return on the first error
		}
	}

	return nil
}

func DBMiddleware(db *gorm.DB) gin.HandlerFunc {
	err := db.AutoMigrate(
		&models.Admin{},
		&models.Artist{},
		&models.ArtistEvent{},
		&models.Command{},
		&models.TicketReservation{},
		&models.Event{},
		&models.ParticipatedEvents{},
		&models.TypeOfTicket{},
		&models.Ticket{},
		&models.Threshold{},
		&models.UserClient{},
		&models.Volunteer{},
		&models.Settings{},
	)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to AutoMigrate schema")
	}

	err = postgresutils.ApplyUniqueConstraints(db)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to apply unique constraints.")
	}

	err = postgresutils.GetArtistByEventFunctionInit(db)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to Create Stored Function: CreateArtistByEvent")
	}

	err = postgresutils.CreateReserveTicketsFunction(db)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to Create Stored Function: ReserveTickets")
	}

	err = postgresutils.CreateCleanupExpiredReservationsFunction(db)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to Create Stored Function: CleanupExpiredReservations")
	}

	err = InitializeSettings(db)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to migrate default settings")
	}

	log.Debug().Msg("Database initialized.")

	return func(ctx *gin.Context) {
		ctx.Set("db", db)
		ctx.Next()
	}
}

func GetDB(ctx *gin.Context) *gorm.DB {
	db, exists := ctx.Get("db")
	if !exists {
		// Handle the case where the DB is not found
		log.Fatal().Msg("Database connection not found")
		return nil
	}
	return db.(*gorm.DB)
}
