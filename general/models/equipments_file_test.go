package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentsFileFuncModels(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		esF.Models(),
	)
}

func TestEquipmentsFileFuncSetModels(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	esF.SetModels([]EquipmentFile{
		equipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		equipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]EquipmentFile{
			equipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		esF.array,
	)
}

func TestEquipmentsFileFuncClone(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedEsF := esF.Clone().(*equipmentsFile)
	esF.array = append(esF.array, equipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedEsF.array[1] = equipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{referenceId: "referenceId2", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		esF,
	)
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{referenceId: "referenceId3", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedEsF,
	)
}

func TestEquipmentsFileFuncToMaps(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
		esF.ToMaps(),
	)
}

func TestEquipmentsFileFuncNewEquipmentsFile(t *testing.T) {
	// Success
	nEsF := NewEquipmentsFile(
		[]EquipmentFile{
			equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{referenceId: "referenceId0", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{referenceId: "referenceId1", requiredStats: "requiredStats", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nEsF,
	)
}
