package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExceptionalTalentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	eTFR := &exceptionalTalentFileRepository{}
	eTF := eTFR.FromMap(map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		eTF,
	)
}

func TestExceptionalTalentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	eTFR := &exceptionalTalentFileRepository{}
	eTsF := eTFR.FromMaps([]map[string]any{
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
		&exceptionalTalentsFile{
			array: []ExceptionalTalentFile{
				exceptionalTalentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		eTsF,
	)
}

func TestExceptionalTalentFileRepositoryFuncNewExceptionalTalentFileRepository(t *testing.T) {
	// Success
	nETFR := NewExceptionalTalentFileRepository()
	assert.Equal(t, &exceptionalTalentFileRepository{}, nETFR)
}
