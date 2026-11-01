package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestUserRepositoryFuncFromMap(t *testing.T) {
	// Success
	uR := &userRepository{}
	u := uR.FromMap(map[string]any{
		"id":         "id1",
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"name":       "user",
		"type_oauth": "google",
	})
	assert.Equal(t,
		user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		u,
	)
}

func TestUserRepositoryFuncFromMaps(t *testing.T) {
	// Success
	uR := &userRepository{}
	us := uR.FromMaps([]map[string]any{
		{
			"id":         "id0",
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"name":       "user",
			"type_oauth": "google",
		},
		{
			"id":         "id1",
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"name":       "user",
			"type_oauth": "google",
		},
	})
	assert.Equal(
		t,
		&users{
			array: []User{
				user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
				user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			},
		},
		us,
	)
}

func TestUserRepositoryFuncNewUserRepository(t *testing.T) {
	// Success
	nUR := NewUserRepository()
	assert.Equal(t, &userRepository{}, nUR)
}
