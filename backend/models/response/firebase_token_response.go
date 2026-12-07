package response

type TokenExchangeResponse struct {
	IDToken string `json:"idToken"`
	// Other fields like refreshToken, expiresIn, etc., are also returned
}
