package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGoogleOAuthsV1UserInfoFuncModels(t *testing.T) {
	// Success
	gOAsVUI := &googleOAuthsV1UserInfo{
		array: []GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
	}
	assert.Equal(
		t,
		[]GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
		gOAsVUI.Models(),
	)
}

func TestGoogleOAuthsV1UserInfoFuncSetModels(t *testing.T) {
	// Success
	gOAsVUI := &googleOAuthsV1UserInfo{
		array: []GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
	}
	gOAsVUI.SetModels([]GoogleOAuthV1UserInfo{
		googleOAuthV1UserInfo{id: "id2", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		googleOAuthV1UserInfo{id: "id3", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
	})
	assert.Equal(
		t,
		[]GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id2", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id3", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
		gOAsVUI.array,
	)
}

func TestGoogleOAuthsV1UserInfoFuncClone(t *testing.T) {
	// Success
	gOAsVUI := &googleOAuthsV1UserInfo{
		array: []GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
	}
	clonedGOAsVUI := gOAsVUI.Clone().(*googleOAuthsV1UserInfo)
	gOAsVUI.array = append(gOAsVUI.array, googleOAuthV1UserInfo{id: "id2", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"})
	clonedGOAsVUI.array[1] = googleOAuthV1UserInfo{id: "id3", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"}
	assert.Equal(
		t,
		&googleOAuthsV1UserInfo{
			array: []GoogleOAuthV1UserInfo{
				googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
				googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
				googleOAuthV1UserInfo{id: "id2", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			},
		},
		gOAsVUI,
	)
	assert.Equal(
		t,
		&googleOAuthsV1UserInfo{
			array: []GoogleOAuthV1UserInfo{
				googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
				googleOAuthV1UserInfo{id: "id3", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			},
		},
		clonedGOAsVUI,
	)
}

func TestGoogleOAuthsV1UserInfoFuncToMaps(t *testing.T) {
	// Success
	gOAsVUI := &googleOAuthsV1UserInfo{
		array: []GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		gOAsVUI.ToMaps(),
	)
}

func TestGoogleOAuthsV1UserInfoFuncNewGoogleOAuthsV1UserInfo(t *testing.T) {
	// Success
	nGOAsVUI := NewGoogleOAuthsV1UserInfo(
		[]GoogleOAuthV1UserInfo{
			googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
		},
	)
	assert.Equal(
		t,
		&googleOAuthsV1UserInfo{
			array: []GoogleOAuthV1UserInfo{
				googleOAuthV1UserInfo{id: "id0", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
				googleOAuthV1UserInfo{id: "id1", email: "google@gmail.com", verifiedEmail: true, name: "name", givenName: "givenName", familyName: "familyName", picture: "picture"},
			},
		},
		nGOAsVUI,
	)
}
