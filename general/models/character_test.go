package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestCharacterFuncId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "id0", c.Id())
}

func TestCharacterFuncUserId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "userId", c.UserId())
}

func TestCharacterFuncIteration(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, 1, c.Iteration())
}

func TestCharacterFuncCreatedAt(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), c.CreatedAt())
}

func TestCharacterFuncDeadAt(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), c.DeadAt())
}

func TestCharacterFuncGenderId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "genderId", c.GenderId())
}

func TestCharacterFuncRaceId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "raceId", c.RaceId())
}

func TestCharacterFuncClassId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "classId", c.ClassId())
}

func TestCharacterFuncOriginId(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, "originId", c.OriginId())
}

func TestCharacterFuncClone(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	clonedC := c.Clone()
	assert.True(t, c == clonedC)
}

func TestCharacterFuncToMap(t *testing.T) {
	// Success
	c := character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"}
	assert.Equal(t, map[string]any{
		"id":         "id0",
		"user_id":    "userId",
		"iteration":  1,
		"created_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"dead_at":    time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC),
		"gender_id":  "genderId",
		"race_id":    "raceId",
		"class_id":   "classId",
		"origin_id":  "originId",
	}, c.ToMap())
}

func TestCharacterFuncNewCharacter(t *testing.T) {
	// Success
	nC := NewCharacter("id0", "userId", 1, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), "genderId", "raceId", "classId", "originId").(character)
	assert.Equal(
		t,
		character{id: "id0", userId: "userId", iteration: 1, createdAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), deadAt: time.Date(2010, time.November, 10, 23, 0, 0, 0, time.UTC), genderId: "genderId", raceId: "raceId", classId: "classId", originId: "originId"},
		nC,
	)
}
