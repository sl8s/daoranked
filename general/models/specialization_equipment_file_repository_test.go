package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationEquipmentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	sEFR := &specializationEquipmentFileRepository{}
	sEF := sEFR.FromMap(map[string]any{
		"reference_id":      "referenceId1",
		"specialization_id": "specializationId",
		"required_stats":    "requiredStats",
		"name":              "name",
		"image_url":         "imageURL",
		"url":               "uRL",
	})
	assert.Equal(t,
		specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		sEF,
	)
}

func TestSpecializationEquipmentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	sEFR := &specializationEquipmentFileRepository{}
	ssEsF := sEFR.FromMaps([]map[string]any{
		{
			"reference_id":      "referenceId0",
			"specialization_id": "specializationId",
			"required_stats":    "requiredStats",
			"name":              "name",
			"image_url":         "imageURL",
			"url":               "uRL",
		},
		{
			"reference_id":      "referenceId1",
			"specialization_id": "specializationId",
			"required_stats":    "requiredStats",
			"name":              "name",
			"image_url":         "imageURL",
			"url":               "uRL",
		},
	})
	assert.Equal(
		t,
		&specializationsEquipmentsFile{
			array: []SpecializationEquipmentFile{
				specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssEsF,
	)
}

func TestSpecializationEquipmentFileRepositoryFuncNewSpecializationEquipmentFileRepository(t *testing.T) {
	// Success
	nSEFR := NewSpecializationEquipmentFileRepository()
	assert.Equal(t, &specializationEquipmentFileRepository{}, nSEFR)
}
