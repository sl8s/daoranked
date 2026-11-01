package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestUserFuncId(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(t, "id1", u.Id())
}

func TestUserFuncCreatedAt(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), u.CreatedAt())
}

func TestUserFuncName(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(t, "user", u.Name())
}

func TestUserFuncTypeOAuth(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(t, "google", u.TypeOAuth())
}

func TestUserFuncClone(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	clonedU := u.Clone()
	assert.True(t, u == clonedU)
}

func TestUserFuncToMap(t *testing.T) {
	// Success
	u := user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(t, map[string]any{
		"id":         "id1",
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"name":       "user",
		"type_oauth": "google",
	}, u.ToMap())
}

func TestUserFuncNewUser(t *testing.T) {
	// Success
	nU := NewUser("id1", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), "user", "google")
	assert.Equal(
		t,
		user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		nU,
	)
}
