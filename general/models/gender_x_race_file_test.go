package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenderXRaceFileFuncId(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", gXRF.Id())
}

func TestGenderXRaceFileFuncName(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", gXRF.Name())
}

func TestGenderXRaceFileFuncImageURL(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", gXRF.ImageURL())
}

func TestGenderXRaceFileFuncURL(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", gXRF.URL())
}

func TestGenderXRaceFileFuncClone(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedGXRF := gXRF.Clone()
	assert.True(t, gXRF == clonedGXRF)
}

func TestGenderXRaceFileFuncToMap(t *testing.T) {
	// Success
	gXRF := genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, gXRF.ToMap())
}

func TestGenderXRaceFileFuncNewGenderXRaceFile(t *testing.T) {
	// Success
	nGXRF := NewGenderXRaceFile("id1", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nGXRF,
	)
}
