package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthFuncId(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "accessToken0", gOA.Id())
}

func TestGoogleOAuthFuncAccessToken(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "accessToken0", gOA.AccessToken())
}

func TestGoogleOAuthFuncExpiresIn(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, 3600, gOA.ExpiresIn())
}

func TestGoogleOAuthFuncIdToken(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "idToken", gOA.IdToken())
}

func TestGoogleOAuthFuncRefreshToken(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "refreshToken", gOA.RefreshToken())
}

func TestGoogleOAuthFuncScope(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "scope", gOA.Scope())
}

func TestGoogleOAuthFuncTokenType(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, "tokenType", gOA.TokenType())
}

func TestGoogleOAuthFuncClone(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	clonedGOA := gOA.Clone()
	assert.True(t, gOA == clonedGOA)
}

func TestGoogleOAuthFuncToMap(t *testing.T) {
	// Success
	gOA := googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(t, map[string]any{
		"access_token":  "accessToken0",
		"expires_in":    3600,
		"id_token":      "idToken",
		"refresh_token": "refreshToken",
		"scope":         "scope",
		"token_type":    "tokenType",
	}, gOA.ToMap())
}

func TestGoogleOAuthFuncNewGoogleOAuth(t *testing.T) {
	// Success
	nGOA := NewGoogleOAuth("accessToken0", 3600, "idToken", "refreshToken", "scope", "tokenType")
	assert.Equal(
		t,
		googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		nGOA,
	)
}
