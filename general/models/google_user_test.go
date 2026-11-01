package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestGoogleUserFuncId(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(t, "id1", gU.Id())
}

func TestGoogleUserFuncUserId(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(t, "userId", gU.UserId())
}

func TestGoogleUserFuncCreatedAt(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), gU.CreatedAt())
}

func TestGoogleUserFuncEmail(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(t, "google@gmail.com", gU.Email())
}

func TestGoogleUserFuncClone(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	clonedGU := gU.Clone()
	assert.True(t, gU == clonedGU)
}

func TestGoogleUserFuncToMap(t *testing.T) {
	// Success
	gU := googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(t, map[string]any{
		"id":         "id1",
		"user_id":    "userId",
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"email":      "google@gmail.com",
	}, gU.ToMap())
}

func TestGoogleUserFuncNewGoogleUser(t *testing.T) {
	// Success
	nGU := NewGoogleUser("id1", "userId", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), "google@gmail.com")
	assert.Equal(
		t,
		googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		nGU,
	)
}
