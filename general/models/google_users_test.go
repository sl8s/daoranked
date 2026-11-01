package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestGoogleUsersFuncModels(t *testing.T) {
	// Success
	gUs := &googleUsers{
		array: []GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
	}
	assert.Equal(
		t,
		[]GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
		gUs.Models(),
	)
}

func TestGoogleUsersFuncSetModels(t *testing.T) {
	// Success
	gUs := &googleUsers{
		array: []GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
	}
	gUs.SetModels([]GoogleUser{
		googleUser{id: "id2", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		googleUser{id: "id3", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
	})
	assert.Equal(
		t,
		[]GoogleUser{
			googleUser{id: "id2", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id3", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
		gUs.array,
	)
}

func TestGoogleUsersFuncClone(t *testing.T) {
	// Success
	gUs := &googleUsers{
		array: []GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
	}
	clonedGUs := gUs.Clone().(*googleUsers)
	gUs.array = append(gUs.array, googleUser{id: "id2", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"})
	clonedGUs.array[1] = googleUser{id: "id3", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"}
	assert.Equal(
		t,
		&googleUsers{
			array: []GoogleUser{
				googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
				googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
				googleUser{id: "id2", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			},
		},
		gUs,
	)
	assert.Equal(
		t,
		&googleUsers{
			array: []GoogleUser{
				googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
				googleUser{id: "id3", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			},
		},
		clonedGUs,
	)
}

func TestGoogleUsersFuncToMaps(t *testing.T) {
	// Success
	gUs := &googleUsers{
		array: []GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		gUs.ToMaps(),
	)
}

func TestGoogleUsersFuncNewGoogleUsers(t *testing.T) {
	// Success
	nGUs := NewGoogleUsers(
		[]GoogleUser{
			googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
		},
	)
	assert.Equal(
		t,
		&googleUsers{
			array: []GoogleUser{
				googleUser{id: "id0", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
				googleUser{id: "id1", userId: "userId", createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), email: "google@gmail.com"},
			},
		},
		nGUs,
	)
}
