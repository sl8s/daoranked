package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthV1UserInfoFuncId(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "id0", gOAVUI.Id())
}

func TestGoogleOAuthV1UserInfoFuncEmail(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "google@gmail.com", gOAVUI.Email())
}

func TestGoogleOAuthV1UserInfoFuncVerifiedEmail(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, true, gOAVUI.VerifiedEmail())
}

func TestGoogleOAuthV1UserInfoFuncName(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "name", gOAVUI.Name())
}

func TestGoogleOAuthV1UserInfoFuncGivenName(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "givenName", gOAVUI.GivenName())
}

func TestGoogleOAuthV1UserInfoFuncFamilyName(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "familyName", gOAVUI.FamilyName())
}

func TestGoogleOAuthV1UserInfoFuncPicture(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, "picture", gOAVUI.Picture())
}

func TestGoogleOAuthV1UserInfoFuncClone(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	clonedGOAVUI := gOAVUI.Clone()
	assert.True(t, gOAVUI == clonedGOAVUI)
}

func TestGoogleOAuthV1UserInfoFuncToMap(t *testing.T) {
	// Success
	gOAVUI := googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(t, map[string]any{
		"id":             "id0",
		"email":          "google@gmail.com",
		"verified_email": true,
		"name":           "name",
		"given_name":     "givenName",
		"family_name":    "familyName",
		"picture":        "picture",
	}, gOAVUI.ToMap())
}

func TestGoogleOAuthV1UserInfoFuncNewGoogleOAuthV1UserInfo(t *testing.T) {
	// Success
	nGOAVUI := NewGoogleOAuthV1UserInfo("id0", "google@gmail.com", true, "name", "givenName", "familyName", "picture")
	assert.Equal(
		t,
		googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		nGOAVUI,
	)
}
