package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"

	"backend/api/models"
	service_interface "backend/api/services/interface"
)

// AuthService coordinates user provisioning, ensuring atomicity across SQL and Firebase.
type AuthService struct {
	DB                   *gorm.DB
	Firebase             FirebaseService
	AdminRoleService     AdminService
	VolunteerRoleService VolunteerService
	ClientService        UserClientService
}

// NewAuthService initializes the service with all required dependencies.
func NewAuthService(
	db *gorm.DB,
	firebaseService FirebaseService,
	adminService AdminService,
	volunteerService VolunteerService,
	userService UserClientService,
) *AuthService {
	return &AuthService{
		DB:                   db,
		Firebase:             firebaseService,
		AdminRoleService:     adminService,
		VolunteerRoleService: volunteerService,
		ClientService:        userService,
	}
}

// registerUserInternal is the core function implementing the transactional provisioning pattern.
// 1. Check existence in DB.
// 2. Start SQL Transaction.
// 3. Create SQL Record.
// 4. Set Firebase Claim (Rollback SQL if this fails).
// 5. Commit SQL Transaction.
func (s *AuthService) registerUserInternal(
	ctx context.Context,
	uid uuid.UUID,
	roleService service_interface.RoleService,
) (any, error) {
	role := roleService.RoleName()

	// 1. Check for existing record in the target role
	log.Debug().Msg("Check if existing record exists")
	existing, _ := roleService.GetByUID(uid)
	if existing != nil {
		log.Debug().Msg("Record exists. Returning existing record")
		return existing, nil
	}

	// 2. Start a database transaction.
	tx := s.DB.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to start database transaction: %w", tx.Error)
	}

	// 3. Create the SQL record within the transaction.
	log.Debug().Msg("Starting to create new user")
	record, dbErr := roleService.CreateTx(tx, uid)
	if dbErr != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create SQL record for %s: %w", role, dbErr)
	}

	// 4. Set the Custom Claim (Firebase part).
	fbErr := s.Firebase.SetUserRoleClaim(ctx, uid, role)
	if fbErr != nil {
		// If Firebase fails, rollback the SQL transaction to prevent half-provisioned users.
		tx.Rollback()
		return nil, fmt.Errorf("failed to set Firebase claim for %s: %w", role, fbErr)
	}

	// 5. Commit the database transaction.
	log.Debug().Msg("Commiting new user to database")
	if commitErr := tx.Commit().Error; commitErr != nil {
		// Log this critical error; the user record might be inconsistent in Firebase if the commit failed unexpectedly.
		return nil, fmt.Errorf("failed to commit database transaction: %w", commitErr)
	}

	return record, nil
}

// RegisterClient handles client self-registration.
func (s *AuthService) RegisterClient(
	ctx context.Context,
	uid uuid.UUID,
) (*models.UserClient, error) {
	record, err := s.registerUserInternal(ctx, uid, &s.ClientService)
	if err != nil {
		return nil, err
	}
	return record.(*models.UserClient), nil
}

// RegisterAdmin handles administrative creation of a new admin.
func (s *AuthService) RegisterAdmin(ctx context.Context, uid uuid.UUID) (*models.Admin, error) {
	record, err := s.registerUserInternal(ctx, uid, &s.AdminRoleService)
	if err != nil {
		return nil, err
	}
	return record.(*models.Admin), nil
}

// RegisterVolunteer handles administrative creation of a new volunteer.
func (s *AuthService) RegisterVolunteer(
	ctx context.Context,
	uid uuid.UUID,
) (*models.Volunteer, error) {
	record, err := s.registerUserInternal(ctx, uid, &s.VolunteerRoleService)
	if err != nil {
		return nil, err
	}
	return record.(*models.Volunteer), nil
}

func (s *AuthService) RevokeTokenForUser(ctx context.Context, uid string) error {
	err := s.Firebase.RevokeAllTokensForUser(ctx, uid)
	return err
}

func (s *AuthService) CreateCustomTokenForDev(
	ctx context.Context,
	uid uuid.UUID,
	devClaims map[string]any,
) (string, error) {
	token, err := s.Firebase.CreateCustomTokenForDev(ctx, uid, devClaims)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) ValidateCustomToken(customToken string) (string, error) {
	token, err := s.Firebase.ValidateCustomToken(customToken)
	if err != nil {
		return "", err
	}

	return token, nil
}
