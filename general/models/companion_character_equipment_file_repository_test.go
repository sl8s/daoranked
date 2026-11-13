package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharacterEquipmentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	cCEFR := &companionCharacterEquipmentFileRepository{}
	cCEF := cCEFR.FromMap(map[string]any{
		"reference_id":           "referenceId1",
		"companion_character_id": "companionCharacterId",
		"required_stats":         "requiredStats",
		"name":                   "name",
		"image_url":              "imageURL",
		"url":                    "uRL",
	})
	assert.Equal(t,
		companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		cCEF,
	)
}

func TestCompanionCharacterEquipmentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cCEFR := &companionCharacterEquipmentFileRepository{}
	cCsEsF := cCEFR.FromMaps([]map[string]any{
		{
			"reference_id":           "referenceId0",
			"companion_character_id": "companionCharacterId",
			"required_stats":         "requiredStats",
			"name":                   "name",
			"image_url":              "imageURL",
			"url":                    "uRL",
		},
		{
			"reference_id":           "referenceId1",
			"companion_character_id": "companionCharacterId",
			"required_stats":         "requiredStats",
			"name":                   "name",
			"image_url":              "imageURL",
			"url":                    "uRL",
		},
	})
	assert.Equal(
		t,
		&companionCharactersEquipmentsFile{
			array: []CompanionCharacterEquipmentFile{
				companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cCsEsF,
	)
}

func TestCompanionCharacterEquipmentFileRepositoryFuncNewCompanionCharacterEquipmentFileRepository(t *testing.T) {
	// Success
	nCCEFR := NewCompanionCharacterEquipmentFileRepository()
	assert.Equal(t, &companionCharacterEquipmentFileRepository{}, nCCEFR)
}
