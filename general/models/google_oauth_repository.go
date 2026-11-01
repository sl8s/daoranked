package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type GoogleOAuthRepository[T GoogleOAuth, Y GoogleOAuths[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type googleOAuthRepository struct {
}

func (gOAR *googleOAuthRepository) Dispose() {
}

func (gOAR *googleOAuthRepository) FromMap(m map[string]any) GoogleOAuth {
	return googleOAuth{
		accessToken:  smvgo.GetSafeValue[string](m, "access_token", ""),
		expiresIn:    smvgo.GetSafeValue[int](m, "expires_in", -1),
		idToken:      smvgo.GetSafeValue[string](m, "id_token", ""),
		refreshToken: smvgo.GetSafeValue[string](m, "refresh_token", ""),
		scope:        smvgo.GetSafeValue[string](m, "scope", ""),
		tokenType:    smvgo.GetSafeValue[string](m, "token_type", ""),
	}
}

func (gOAR *googleOAuthRepository) FromMaps(ms []map[string]any) GoogleOAuths[GoogleOAuth] {
	array := make([]GoogleOAuth, 0, len(ms))
	for _, m := range ms {
		array = append(array, gOAR.FromMap(m))
	}
	return &googleOAuths{array: array}
}

func (gOAR *googleOAuthRepository) final() {
}

func NewGoogleOAuthRepository() GoogleOAuthRepository[GoogleOAuth, GoogleOAuths[GoogleOAuth]] {
	return &googleOAuthRepository{}
}
