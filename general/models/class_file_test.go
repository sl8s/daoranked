package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassFileFuncId(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId1_raceId2", cF.Id())
}

func TestClassFileFuncClassId(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId1", cF.ClassId())
}

func TestClassFileFuncRaceId(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "raceId2", cF.RaceId())
}

func TestClassFileFuncName(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", cF.Name())
}

func TestClassFileFuncImageURL(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", cF.ImageURL())
}

func TestClassFileFuncURL(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", cF.URL())
}

func TestClassFileFuncClone(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedCF := cF.Clone()
	assert.True(t, cF == clonedCF)
}

func TestClassFileFuncToMap(t *testing.T) {
	// Success
	cF := classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"class_id":  "classId1",
		"race_id":   "raceId2",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, cF.ToMap())
}

func TestClassFileFuncNewClassFile(t *testing.T) {
	// Success
	nCF := NewClassFile("classId1", "raceId2", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nCF,
	)
}
