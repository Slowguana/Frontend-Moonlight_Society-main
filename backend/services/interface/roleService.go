package service_interface

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleService defines the necessary transactional CRUD operations for any role type.
// This allows AuthService to be agnostic about the specific underlying model (Admin, Volunteer, Client).
type RoleService interface {
	// GetByUID retrieves a user by their Firebase UID for existence checks.
	GetByUID(uid uuid.UUID) (any, error)

	// CreateTx creates a new user record within the provided transaction scope.
	CreateTx(tx *gorm.DB, uid uuid.UUID) (any, error)

	// RoleName returns the string identifier for this service's role (e.g., "admin").
	RoleName() string
}

// FirebaseAuthService defines the contract for Firebase Admin SDK interactions.
type FirebaseAuthService interface {
	// SetUserRoleClaim sets the custom role claim on the Firebase user, ensuring authorization is correct.
	SetUserRoleClaim(ctx context.Context, uid uuid.UUID, role string) error

	// VerifyIDToken is a placeholder for your existing token verification
	VerifyIDToken(ctx context.Context, idToken string) (any, error)
}
