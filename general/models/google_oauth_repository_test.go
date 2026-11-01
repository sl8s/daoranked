package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthRepositoryFuncFromMap(t *testing.T) {
	// Success
	gOAR := &googleOAuthRepository{}
	gOA := gOAR.FromMap(map[string]any{
		"access_token":  "accessToken1",
		"expires_in":    3600,
		"id_token":      "idToken",
		"refresh_token": "refreshToken",
		"scope":         "scope",
		"token_type":    "tokenType",
	})
	assert.Equal(t,
		googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		gOA,
	)
}

func TestGoogleOAuthRepositoryFuncFromMaps(t *testing.T) {
	// Success
	gOAR := &googleOAuthRepository{}
	gOAs := gOAR.FromMaps([]map[string]any{
		{
			"access_token":  "accessToken0",
			"expires_in":    3600,
			"id_token":      "idToken",
			"refresh_token": "refreshToken",
			"scope":         "scope",
			"token_type":    "tokenType",
		},
		{
			"access_token":  "accessToken1",
			"expires_in":    3600,
			"id_token":      "idToken",
			"refresh_token": "refreshToken",
			"scope":         "scope",
			"token_type":    "tokenType",
		},
	})
	assert.Equal(
		t,
		&googleOAuths{
			array: []GoogleOAuth{
				googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
				googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			},
		},
		gOAs,
	)
}

func TestGoogleOAuthRepositoryFuncNewGoogleOAuthRepository(t *testing.T) {
	// Success
	nGOAR := NewGoogleOAuthRepository()
	assert.Equal(t, &googleOAuthRepository{}, nGOAR)
}
