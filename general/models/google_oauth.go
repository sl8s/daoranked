package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GoogleOAuth interface {
	smvgo.IModel
	AccessToken() string
	ExpiresIn() int
	IdToken() string
	RefreshToken() string
	Scope() string
	TokenType() string
	final()
}

type googleOAuth struct {
	accessToken  string
	expiresIn    int
	idToken      string
	refreshToken string
	scope        string
	tokenType    string
}

func (gOA googleOAuth) Id() string {
	return gOA.accessToken
}

func (gOA googleOAuth) AccessToken() string {
	return gOA.accessToken
}

func (gOA googleOAuth) ExpiresIn() int {
	return gOA.expiresIn
}

func (gOA googleOAuth) IdToken() string {
	return gOA.idToken
}

func (gOA googleOAuth) RefreshToken() string {
	return gOA.refreshToken
}

func (gOA googleOAuth) Scope() string {
	return gOA.scope
}

func (gOA googleOAuth) TokenType() string {
	return gOA.tokenType
}

func (gOA googleOAuth) Clone() smvgo.IModel {
	return googleOAuth{
		accessToken:  gOA.accessToken,
		expiresIn:    gOA.expiresIn,
		idToken:      gOA.idToken,
		refreshToken: gOA.refreshToken,
		scope:        gOA.scope,
		tokenType:    gOA.tokenType,
	}
}

func (gOA googleOAuth) ToMap() map[string]any {
	return map[string]any{
		"access_token":  gOA.accessToken,
		"expires_in":    gOA.expiresIn,
		"id_token":      gOA.idToken,
		"refresh_token": gOA.refreshToken,
		"scope":         gOA.scope,
		"token_type":    gOA.tokenType,
	}
}

func (gOA googleOAuth) final() {
}

func NewGoogleOAuth(accessToken string, expiresIn int, idToken string, refreshToken string, scope string, tokenType string) GoogleOAuth {
	return googleOAuth{
		accessToken:  accessToken,
		expiresIn:    expiresIn,
		idToken:      idToken,
		refreshToken: refreshToken,
		scope:        scope,
		tokenType:    tokenType,
	}
}
