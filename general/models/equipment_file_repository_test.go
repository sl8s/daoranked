package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	eFR := &equipmentFileRepository{}
	eF := eFR.FromMap(map[string]any{
		"reference_id":   "referenceId1",
		"required_stats": "requiredStats",
		"name":           "name",
		"image_url":      "imageURL",
		"url":            "uRL",
	})
	assert.Equal(t,
		equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		eF,
	)
}

func TestEquipmentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	eFR := &equipmentFileRepository{}
	esF := eFR.FromMaps([]map[string]any{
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
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		esF,
	)
}

func TestEquipmentFileRepositoryFuncNewEquipmentFileRepository(t *testing.T) {
	// Success
	nEFR := NewEquipmentFileRepository()
	assert.Equal(t, &equipmentFileRepository{}, nEFR)
}
