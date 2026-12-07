package utils

import "slices"

// Custom Claims Keys
const (
	FirebaseClaimKeyRole = "role"
)

// User Roles
const (
	FirebaseRoleAdmin      = "admin"
	FirebaseRoleVolunteer  = "volunteer"
	FirebaseRoleUserClient = "client"
)

var FirebaseRoles = []string{
	FirebaseRoleAdmin,
	FirebaseRoleVolunteer,
	FirebaseRoleUserClient,
}

// ContainsRole checks if a given role string is present in the list of valid roles.
func ContainsRole(role string) bool {
	return slices.Contains(FirebaseRoles, role)
}

// Gin context keys
const (
	// ContextKeyFirebaseApp is the key used to store the firebase.App instance in the Gin context.
	ContextKeyFirebaseApp = "firebaseApp"
	// ContextKeyUID is the key for the authenticated user's Firebase UID.
	ContextKeyUID = "firebaseUID"
	// ContextKeyRole is the key for the authenticated user's custom role claim.
	ContextKeyRole = "firebaseRole"
)
