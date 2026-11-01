package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	eFR := &equipmentFileRepository{}
	eF := eFR.FromMap(map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		eF,
	)
}

func TestEquipmentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	eFR := &equipmentFileRepository{}
	esF := eFR.FromMaps([]map[string]any{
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
	})
	assert.Equal(
		t,
		&equipmentsFile{
			array: []EquipmentFile{
				equipmentFile{id: "id0", name: "name", imageURL: "imageURL", uRL: "uRL"},
				equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
