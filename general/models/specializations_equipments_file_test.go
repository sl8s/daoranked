package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationsEquipmentsFileFuncModels(t *testing.T) {
	// Success
	ssEsF := &specializationsEquipmentsFile{
		array: []SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssEsF.Models(),
	)
}

func TestSpecializationsEquipmentsFileFuncSetModels(t *testing.T) {
	// Success
	ssEsF := &specializationsEquipmentsFile{
		array: []SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	ssEsF.SetModels([]SpecializationEquipmentFile{
		specializationEquipmentFile{referenceId: "referenceId2", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		specializationEquipmentFile{referenceId: "referenceId3", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId2", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId3", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssEsF.array,
	)
}

func TestSpecializationsEquipmentsFileFuncClone(t *testing.T) {
	// Success
	ssEsF := &specializationsEquipmentsFile{
		array: []SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedSsEsF := ssEsF.Clone().(*specializationsEquipmentsFile)
	ssEsF.array = append(ssEsF.array, specializationEquipmentFile{referenceId: "referenceId2", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedSsEsF.array[1] = specializationEquipmentFile{referenceId: "referenceId3", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&specializationsEquipmentsFile{
			array: []SpecializationEquipmentFile{
				specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationEquipmentFile{referenceId: "referenceId2", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssEsF,
	)
	assert.Equal(
		t,
		&specializationsEquipmentsFile{
			array: []SpecializationEquipmentFile{
				specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationEquipmentFile{referenceId: "referenceId3", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedSsEsF,
	)
}

func TestSpecializationsEquipmentsFileFuncToMaps(t *testing.T) {
	// Success
	ssEsF := &specializationsEquipmentsFile{
		array: []SpecializationEquipmentFile{
			specializationEquipmentFile{referenceId: "referenceId0", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			specializationEquipmentFile{referenceId: "referenceId1", specializationId: "specializationId", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		ssEsF.ToMaps(),
	)
}
