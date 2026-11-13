package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCharacterEquipmentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	cEFR := &characterEquipmentFileRepository{}
	cEF := cEFR.FromMap(map[string]any{
		"reference_id":   "referenceId1",
		"required_stats": "requiredStats",
		"name":           "name",
		"image_url":      "imageURL",
		"url":            "uRL",
	})
	assert.Equal(t,
		characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		cEF,
	)
}

func TestCharacterEquipmentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cEFR := &characterEquipmentFileRepository{}
	cEsF := cEFR.FromMaps([]map[string]any{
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
	})
	assert.Equal(
		t,
		&characterEquipmentsFile{
			array: []CharacterEquipmentFile{
				characterEquipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				characterEquipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		cEsF,
	)
}

func TestCharacterEquipmentFileRepositoryFuncNewCharacterEquipmentFileRepository(t *testing.T) {
	// Success
	nCEFR := NewCharacterEquipmentFileRepository()
	assert.Equal(t, &characterEquipmentFileRepository{}, nCEFR)
}
