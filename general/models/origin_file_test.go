package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestOriginFileFuncId(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "originId1_raceId2_classId3", oF.Id())
}

func TestOriginFileFuncOriginId(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "originId1", oF.OriginId())
}

func TestOriginFileFuncRaceId(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "raceId2", oF.RaceId())
}

func TestOriginFileFuncClassId(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId3", oF.ClassId())
}

func TestOriginFileFuncName(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", oF.Name())
}

func TestOriginFileFuncImageURL(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", oF.ImageURL())
}

func TestOriginFileFuncURL(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", oF.URL())
}

func TestOriginFileFuncClone(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedOF := oF.Clone()
	assert.True(t, oF == clonedOF)
}

func TestOriginFileFuncToMap(t *testing.T) {
	// Success
	oF := originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"origin_id": "originId1",
		"race_id":   "raceId2",
		"class_id":  "classId3",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, oF.ToMap())
}

func TestOriginFileFuncNewOriginFile(t *testing.T) {
	// Success
	nOF := NewOriginFile("originId1", "raceId2", "classId3", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		originFile{originId: "originId1", raceId: "raceId2", classId: "classId3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nOF,
	)
}
