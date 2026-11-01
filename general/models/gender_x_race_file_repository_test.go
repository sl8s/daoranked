package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenderXRaceFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	gXRFR := &genderXRaceFileRepository{}
	gXRF := gXRFR.FromMap(map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		gXRF,
	)
}

func TestGenderXRaceFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	gXRFR := &genderXRaceFileRepository{}
	gsXRsF := gXRFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&gendersXRacesFile{
			array: []GenderXRaceFile{
				genderXRaceFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				genderXRaceFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		gsXRsF,
	)
}

func TestGenderXRaceFileRepositoryFuncNewGenderXRaceFileRepository(t *testing.T) {
	// Success
	nGXRFR := NewGenderXRaceFileRepository()
	assert.Equal(t, &genderXRaceFileRepository{}, nGXRFR)
}
