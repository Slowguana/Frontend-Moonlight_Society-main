package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"backend/api/models/response"
	"backend/api/utils"
)

// FirebaseService encapsulates interactions with the Firebase Admin SDK.
type FirebaseService struct {
	authClient *auth.Client
	config     *utils.Config
}

// NewFirebaseService initializes the Firebase authentication client and returns the service.
func NewFirebaseService(app *firebase.App, config *utils.Config) *FirebaseService {
	// The Firebase Auth client is lazily created here once for the lifetime of the service
	authClient, err := app.Auth(context.Background())
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to get Firebase Auth client during service creation")
	}
	return &FirebaseService{
		authClient: authClient,
		config:     config,
	}
}

// SetUserRoleClaim sets a custom claim 'role' for the specified Firebase user UID.
// This is used during registration to assign the user's role (admin, volunteer, or client).
func (s *FirebaseService) SetUserRoleClaim(ctx context.Context, uid uuid.UUID, role string) error {
	claims := map[string]any{utils.FirebaseClaimKeyRole: role}
	if err := s.authClient.SetCustomUserClaims(ctx, uid.String(), claims); err != nil {
		return err
	}
	log.Info().
		Str("uid", uid.String()).
		Str("role", role).
		Msg("Firebase custom claim 'role' set successfully.")
	return nil
}

// VerifyIDToken verifies the Firebase ID token and returns the decoded token.
// The context's Auth client is used by the Authentication Middleware.
func (s *FirebaseService) VerifyIDToken(ctx context.Context, idToken string) (*auth.Token, error) {
	return s.authClient.VerifyIDToken(ctx, idToken)
}

func (s *FirebaseService) RevokeAllTokensForUser(ctx context.Context, uid string) error {
	err := s.authClient.RevokeRefreshTokens(ctx, uid)

	return err
}

func (s *FirebaseService) CreateCustomTokenForDev(
	ctx context.Context,
	uid uuid.UUID,
	devClaims map[string]any,
) (string, error) {
	token, err := s.authClient.CustomTokenWithClaims(ctx, uid.String(), devClaims)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *FirebaseService) ValidateCustomToken(customToken string) (string, error) {
	const exchangeURL = "https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key="
	webAPIKey := s.config.Firebase.WebApiKey

	// 1. Construct the request body
	requestBody := map[string]any{
		"token":             customToken,
		"returnSecureToken": true,
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	// 2. Create the HTTP POST request
	req, err := http.NewRequestWithContext(
		context.Background(),
		"POST",
		exchangeURL+webAPIKey,
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 3. Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// 4. Handle non-200 responses
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf(
			"token exchange failed with status %d: %s",
			resp.StatusCode,
			string(bodyBytes),
		)
	}

	// 5. Decode the response
	var result response.TokenExchangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response body: %w", err)
	}

	// The result.IDToken is the valid JWT signed by Google
	return result.IDToken, nil
}
