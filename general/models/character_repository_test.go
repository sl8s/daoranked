package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestCharacterRepositoryFuncFromMap(t *testing.T) {
	// Success
	cR := &characterRepository{}
	c := cR.FromMap(map[string]any{
		"id":         "id0",
		"user_id":    "userId",
		"iteration":  1,
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"dead_at":    time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC),
		"gender_id":  "genderId",
		"race_id":    "raceId",
		"class_id":   "classId",
		"origin_id":  "originId",
	})
	assert.Equal(t,
		character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		c,
	)
}

func TestCharacterRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cR := &characterRepository{}
	cs := cR.FromMaps([]map[string]any{
		{
			"id":         "id0",
			"user_id":    "userId",
			"iteration":  1,
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"dead_at":    time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC),
			"gender_id":  "genderId",
			"race_id":    "raceId",
			"class_id":   "classId",
			"origin_id":  "originId",
		},
		{
			"id":         "id1",
			"user_id":    "userId",
			"iteration":  1,
			"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"dead_at":    time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC),
			"gender_id":  "genderId",
			"race_id":    "raceId",
			"class_id":   "classId",
			"origin_id":  "originId",
		},
	})
	assert.Equal(
		t,
		&characters{
			array: []Character{
				character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
				character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			},
		},
		cs,
	)
}

func TestCharacterRepositoryFuncNewCharacterRepository(t *testing.T) {
	// Success
	nCR := NewCharacterRepository()
	assert.Equal(t, &characterRepository{}, nCR)
}
