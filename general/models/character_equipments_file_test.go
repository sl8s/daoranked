package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCharacterEquipmentsFileFuncModels(t *testing.T) {
	// Success
	cEsF := &characterEquipmentsFile{
		array: []CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		cEsF.Models(),
	)
}

func TestCharacterEquipmentsFileFuncSetModels(t *testing.T) {
	// Success
	cEsF := &characterEquipmentsFile{
		array: []CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	cEsF.SetModels([]CharacterEquipmentFile{
		characterEquipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		characterEquipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		cEsF.array,
	)
}

func TestCharacterEquipmentsFileFuncClone(t *testing.T) {
	// Success
	cEsF := &characterEquipmentsFile{
		array: []CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedCEsF := cEsF.Clone().(*characterEquipmentsFile)
	cEsF.array = append(cEsF.array, characterEquipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedCEsF.array[1] = characterEquipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&characterEquipmentsFile{
			array: []CharacterEquipmentFile{
				characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				characterEquipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cEsF,
	)
	assert.Equal(
		t,
		&characterEquipmentsFile{
			array: []CharacterEquipmentFile{
				characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				characterEquipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedCEsF,
	)
}

func TestCharacterEquipmentsFileFuncToMaps(t *testing.T) {
	// Success
	cEsF := &characterEquipmentsFile{
		array: []CharacterEquipmentFile{
			characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"reference_id":   "referenceId0",
				"required_stats": "requiredStats",
				"name":           "name",
				"image_url":      "imageURL",
				"url":            "uRL",
			},
			{
				"reference_id":   "referenceId1",
				"required_stats": "requiredStats",
				"name":           "name",
				"image_url":      "imageURL",
				"url":            "uRL",
			},
		},
		cEsF.ToMaps(),
	)
}
