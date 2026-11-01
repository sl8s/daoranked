package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthsFuncModels(t *testing.T) {
	// Success
	gOAs := &googleOAuths{
		array: []GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
	}
	assert.Equal(
		t,
		[]GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
		gOAs.Models(),
	)
}

func TestGoogleOAuthsFuncSetModels(t *testing.T) {
	// Success
	gOAs := &googleOAuths{
		array: []GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
	}
	gOAs.SetModels([]GoogleOAuth{
		googleOAuth{accessToken: "accessToken2", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		googleOAuth{accessToken: "accessToken3", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
	})
	assert.Equal(
		t,
		[]GoogleOAuth{
			googleOAuth{accessToken: "accessToken2", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken3", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
		gOAs.array,
	)
}

func TestGoogleOAuthsFuncClone(t *testing.T) {
	// Success
	gOAs := &googleOAuths{
		array: []GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
	}
	clonedGOAs := gOAs.Clone().(*googleOAuths)
	gOAs.array = append(gOAs.array, googleOAuth{accessToken: "accessToken2", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"})
	clonedGOAs.array[1] = googleOAuth{accessToken: "accessToken3", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"}
	assert.Equal(
		t,
		&googleOAuths{
			array: []GoogleOAuth{
				googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
				googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
				googleOAuth{accessToken: "accessToken2", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			},
		},
		gOAs,
	)
	assert.Equal(
		t,
		&googleOAuths{
			array: []GoogleOAuth{
				googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
				googleOAuth{accessToken: "accessToken3", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			},
		},
		clonedGOAs,
	)
}

func TestGoogleOAuthsFuncToMaps(t *testing.T) {
	// Success
	gOAs := &googleOAuths{
		array: []GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		gOAs.ToMaps(),
	)
}

func TestGoogleOAuthsFuncNewGoogleOAuths(t *testing.T) {
	// Success
	nGOAs := NewGoogleOAuths(
		[]GoogleOAuth{
			googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
		},
	)
	assert.Equal(
		t,
		&googleOAuths{
			array: []GoogleOAuth{
				googleOAuth{accessToken: "accessToken0", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
				googleOAuth{accessToken: "accessToken1", expiresIn: 3600, idToken: "idToken", refreshToken: "refreshToken", scope: "scope", tokenType: "tokenType"},
			},
		},
		nGOAs,
	)
}
