package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentsFileFuncModels(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		esF.Models(),
	)
}

func TestEquipmentsFileFuncSetModels(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	esF.SetModels([]EquipmentFile{
		equipmentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		equipmentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]EquipmentFile{
			equipmentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		esF.array,
	)
}

func TestEquipmentsFileFuncClone(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedEsF := esF.Clone().(*equipmentsFile)
	esF.array = append(esF.array, equipmentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedEsF.array[1] = equipmentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{id: "id2", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		esF,
	)
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{id: "id3", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedEsF,
	)
}

func TestEquipmentsFileFuncToMaps(t *testing.T) {
	// Success
	esF := &equipmentsFile{
		array: []EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id":        "id0",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
			{
				"id":        "id1",
				"name":      "name",
				"image_url": "imageURL",
				"url":       "uRL",
			},
		},
		esF.ToMaps(),
	)
}

func TestEquipmentsFileFuncNewEquipmentsFile(t *testing.T) {
	// Success
	nEsF := NewEquipmentsFile(
		[]EquipmentFile{
			equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
			equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nEsF,
	)
}
