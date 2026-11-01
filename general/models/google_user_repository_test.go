package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestGoogleUserRepositoryFuncFromMap(t *testing.T) {
	// Success
	gUR := &googleUserRepository{}
	gU := gUR.FromMap(map[string]any{
		"id":         "id1",
		"user_id":    "userId",
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"email":      "google@gmail.com",
	})
	assert.Equal(t,
		googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		gU,
	)
}

func TestGoogleUserRepositoryFuncFromMaps(t *testing.T) {
	// Success
	gUR := &googleUserRepository{}
	gUs := gUR.FromMaps([]map[string]any{
		{
			"id":         "id0",
			"user_id":    "userId",
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"email":      "google@gmail.com",
		},
		{
			"id":         "id1",
			"user_id":    "userId",
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"email":      "google@gmail.com",
		},
	})
	assert.Equal(
		t,
		&googleUsers{
			array: []GoogleUser{
				googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
				googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			},
		},
		gUs,
	)
}

func TestGoogleUserRepositoryFuncNewGoogleUserRepository(t *testing.T) {
	// Success
	nGUR := NewGoogleUserRepository()
	assert.Equal(t, &googleUserRepository{}, nGUR)
}
