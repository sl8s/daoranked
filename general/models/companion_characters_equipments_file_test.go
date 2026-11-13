package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCompanionCharactersEquipmentsFileFuncModels(t *testing.T) {
	// Success
	cCsEsF := &companionCharactersEquipmentsFile{
		array: []CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		cCsEsF.Models(),
	)
}

func TestCompanionCharactersEquipmentsFileFuncSetModels(t *testing.T) {
	// Success
	cCsEsF := &companionCharactersEquipmentsFile{
		array: []CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	cCsEsF.SetModels([]CompanionCharacterEquipmentFile{
		companionCharacterEquipmentFile{referenceId: "referenceId2", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		companionCharacterEquipmentFile{referenceId: "referenceId3", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId2", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId3", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		cCsEsF.array,
	)
}

func TestCompanionCharactersEquipmentsFileFuncClone(t *testing.T) {
	// Success
	cCsEsF := &companionCharactersEquipmentsFile{
		array: []CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedCCsEsF := cCsEsF.Clone().(*companionCharactersEquipmentsFile)
	cCsEsF.array = append(cCsEsF.array, companionCharacterEquipmentFile{referenceId: "referenceId2", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedCCsEsF.array[1] = companionCharacterEquipmentFile{referenceId: "referenceId3", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&companionCharactersEquipmentsFile{
			array: []CompanionCharacterEquipmentFile{
				companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterEquipmentFile{referenceId: "referenceId2", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cCsEsF,
	)
	assert.Equal(
		t,
		&companionCharactersEquipmentsFile{
			array: []CompanionCharacterEquipmentFile{
				companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				companionCharacterEquipmentFile{referenceId: "referenceId3", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedCCsEsF,
	)
}

func TestCompanionCharactersEquipmentsFileFuncToMaps(t *testing.T) {
	// Success
	cCsEsF := &companionCharactersEquipmentsFile{
		array: []CompanionCharacterEquipmentFile{
			companionCharacterEquipmentFile{referenceId: "referenceId0", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			companionCharacterEquipmentFile{referenceId: "referenceId1", companionCharacterId: "companionCharacterId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		cCsEsF.ToMaps(),
	)
}
