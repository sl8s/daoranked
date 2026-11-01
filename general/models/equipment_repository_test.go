package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentRepositoryFuncFromMap(t *testing.T) {
	// Success
	eR := &equipmentRepository{}
	e := eR.FromMap(map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
		"index":        0,
	})
	assert.Equal(t,
		equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		e,
	)
}

func TestEquipmentRepositoryFuncFromMaps(t *testing.T) {
	// Success
	eR := &equipmentRepository{}
	es := eR.FromMaps([]map[string]any{
		{
			"id":           "id0",
			"level_id":     "levelId",
			"reference_id": "referenceId",
			"index":        0,
		},
		{
			"id":           "id1",
			"level_id":     "levelId",
			"reference_id": "referenceId",
			"index":        0,
		},
	})
	assert.Equal(
		t,
		&equipments{
			array: []Equipment{
				equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
				equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
			},
		},
		es,
	)
}

func TestEquipmentRepositoryFuncNewEquipmentRepository(t *testing.T) {
	// Success
	nER := NewEquipmentRepository()
	assert.Equal(t, &equipmentRepository{}, nER)
}
