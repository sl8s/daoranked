package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestCharactersFuncModels(t *testing.T) {
	// Success
	cs := &characters{
		array: []Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
	}
	assert.Equal(
		t,
		[]Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
		cs.Models(),
	)
}

func TestCharactersFuncSetModels(t *testing.T) {
	// Success
	cs := &characters{
		array: []Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
	}
	cs.SetModels([]Character{
		character{id: "id2", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		character{id: "id3", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
	})
	assert.Equal(
		t,
		[]Character{
			character{id: "id2", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id3", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
		cs.array,
	)
}

func TestCharactersFuncClone(t *testing.T) {
	// Success
	cs := &characters{
		array: []Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
	}
	clonedCs := cs.Clone().(*characters)
	cs.array = append(cs.array, character{id: "id2", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"})
	clonedCs.array[1] = character{id: "id3", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(
		t,
		&characters{
			array: []Character{
				character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
				character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
				character{id: "id2", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			},
		},
		cs,
	)
	assert.Equal(
		t,
		&characters{
			array: []Character{
				character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
				character{id: "id3", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			},
		},
		clonedCs,
	)
}

func TestCharactersFuncToMaps(t *testing.T) {
	// Success
	cs := &characters{
		array: []Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		cs.ToMaps(),
	)
}

func TestCharactersFuncNewCharacters(t *testing.T) {
	// Success
	nCs := NewCharacters(
		[]Character{
			character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		},
	).(*characters)
	assert.Equal(
		t,
		&characters{
			array: []Character{
				character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
				character{id: "id1", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
			},
		},
		nCs,
	)
}
