package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassFileFuncId(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", cF.Id())
}

func TestClassFileFuncRaceId(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "raceId", cF.RaceId())
}

func TestClassFileFuncName(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", cF.Name())
}

func TestClassFileFuncImageURL(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", cF.ImageURL())
}

func TestClassFileFuncURL(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", cF.URL())
}

func TestClassFileFuncClone(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedCF := cF.Clone()
	assert.True(t, cF == clonedCF)
}

func TestClassFileFuncToMap(t *testing.T) {
	// Success
	cF := classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"race_id":   "raceId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, cF.ToMap())
}

func TestClassFileFuncNewClassFile(t *testing.T) {
	// Success
	nCF := NewClassFile("id1", "raceId", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nCF,
	)
}
