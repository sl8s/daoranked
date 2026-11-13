package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharacterFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	cCFR := &companionCharacterFileRepository{}
	cCF := cCFR.FromMap(map[string]any{
		"id":        "id0",
		"name":      "name",
		"gender_id": "genderId",
		"race_id":   "raceId",
		"class_id":  "classId",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
		cCF,
	)
}

func TestCompanionCharacterFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cCFR := &companionCharacterFileRepository{}
	cCsF := cCFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"name":      "name",
			"gender_id": "genderId",
			"race_id":   "raceId",
			"class_id":  "classId",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"name":      "name",
			"gender_id": "genderId",
			"race_id":   "raceId",
			"class_id":  "classId",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&companionCharactersFile{
			array: []CompanionCharacterFile{
				companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cCsF,
	)
}

func TestCompanionCharacterFileRepositoryFuncNewCompanionCharacterFileRepository(t *testing.T) {
	// Success
	nCCFR := NewCompanionCharacterFileRepository()
	assert.Equal(t, &companionCharacterFileRepository{}, nCCFR)
}
