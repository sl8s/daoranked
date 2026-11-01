package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestUsersFuncModels(t *testing.T) {
	// Success
	us := &users{
		array: []User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
	}
	assert.Equal(
		t,
		[]User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
		us.Models(),
	)
}

func TestUsersFuncSetModels(t *testing.T) {
	// Success
	us := &users{
		array: []User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
	}
	us.SetModels([]User{
		user{id: "id2", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		user{id: "id3", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
	})
	assert.Equal(
		t,
		[]User{
			user{id: "id2", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id3", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
		us.array,
	)
}

func TestUsersFuncClone(t *testing.T) {
	// Success
	us := &users{
		array: []User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
	}
	clonedUs := us.Clone().(*users)
	us.array = append(us.array, user{id: "id2", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"})
	clonedUs.array[1] = user{id: "id3", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"}
	assert.Equal(
		t,
		&users{
			array: []User{
				user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
				user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
				user{id: "id2", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			},
		},
		us,
	)
	assert.Equal(
		t,
		&users{
			array: []User{
				user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
				user{id: "id3", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			},
		},
		clonedUs,
	)
}

func TestUsersFuncToMaps(t *testing.T) {
	// Success
	us := &users{
		array: []User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		us.ToMaps(),
	)
}

func TestUsersFuncNewUsers(t *testing.T) {
	// Success
	nUs := NewUsers(
		[]User{
			user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
		},
	)
	assert.Equal(
		t,
		&users{
			array: []User{
				user{id: "id0", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
				user{id: "id1", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), name: "user", typeOAuth: "google"},
			},
		},
		nUs,
	)
}
