package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginFileFuncId(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", oF.Id())
}

func TestOriginFileFuncRaceId(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "raceId", oF.RaceId())
}

func TestOriginFileFuncClassId(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId", oF.ClassId())
}

func TestOriginFileFuncName(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", oF.Name())
}

func TestOriginFileFuncImageURL(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", oF.ImageURL())
}

func TestOriginFileFuncURL(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", oF.URL())
}

func TestOriginFileFuncClone(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedOF := oF.Clone()
	assert.True(t, oF == clonedOF)
}

func TestOriginFileFuncToMap(t *testing.T) {
	// Success
	oF := originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"race_id":   "raceId",
		"class_id":  "classId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, oF.ToMap())
}

func TestOriginFileFuncNewOriginFile(t *testing.T) {
	// Success
	nOF := NewOriginFile("id1", "raceId", "classId", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		originFile{id: "id1", raceId: "raceId", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nOF,
	)
}
