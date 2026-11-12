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
	})
	assert.Equal(t,
		companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId"},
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
		},
		{
			"id":        "id1",
			"name":      "name",
			"gender_id": "genderId",
			"race_id":   "raceId",
			"class_id":  "classId",
		},
	})
	assert.Equal(
		t,
		&companionCharactersFile{
			array: []CompanionCharacterFile{
				companionCharacterFile{id: "id0", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId"},
				companionCharacterFile{id: "id1", name: "name", genderId: "genderId", raceId: "raceId", classId: "classId"},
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
