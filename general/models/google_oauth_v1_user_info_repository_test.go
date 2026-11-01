package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthV1UserInfoRepositoryFuncFromMap(t *testing.T) {
	// Success
	gOAVUIR := &googleOAuthV1UserInfoRepository{}
	gOAVUI := gOAVUIR.FromMap(map[string]any{
		"id":             "id1",
		"email":          "google@gmail.com",
		"verified_email": true,
		"name":           "name",
		"given_name":     "givenName",
		"family_name":    "familyName",
		"picture":        "picture",
	})
	assert.Equal(t,
		googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		gOAVUI,
	)
}

func TestGoogleOAuthV1UserInfoRepositoryFuncFromMaps(t *testing.T) {
	// Success
	gOAVUIR := &googleOAuthV1UserInfoRepository{}
	gOAsVUI := gOAVUIR.FromMaps([]map[string]any{
		{
			"id":             "id0",
			"email":          "google@gmail.com",
			"verified_email": true,
			"name":           "name",
			"given_name":     "givenName",
			"family_name":    "familyName",
			"picture":        "picture",
		},
		{
			"id":             "id1",
			"email":          "google@gmail.com",
			"verified_email": true,
			"name":           "name",
			"given_name":     "givenName",
			"family_name":    "familyName",
			"picture":        "picture",
		},
	})
	assert.Equal(
		t,
		&googleOAuthsV1UserInfo{
			array: []GoogleOAuthV1UserInfo{
				googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
				googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			},
		},
		gOAsVUI,
	)
}

func TestGoogleOAuthV1UserInfoRepositoryFuncNewGoogleOAuthV1UserInfoRepository(t *testing.T) {
	// Success
	nGOAVUIR := NewGoogleOAuthV1UserInfoRepository()
	assert.Equal(t, &googleOAuthV1UserInfoRepository{}, nGOAVUIR)
}
