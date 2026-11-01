package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentsFuncModels(t *testing.T) {
	// Success
	es := &equipments{
		array: []Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
	}
	assert.Equal(
		t,
		[]Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
		es.Models(),
	)
}

func TestEquipmentsFuncSetModels(t *testing.T) {
	// Success
	es := &equipments{
		array: []Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
	}
	es.SetModels([]Equipment{
		equipment{id: "id2", levelId: "levelId", referenceId: "referenceId", index: 0},
		equipment{id: "id3", levelId: "levelId", referenceId: "referenceId", index: 0},
	})
	assert.Equal(
		t,
		[]Equipment{
			equipment{id: "id2", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id3", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
		es.array,
	)
}

func TestEquipmentsFuncClone(t *testing.T) {
	// Success
	es := &equipments{
		array: []Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
	}
	clonedEs := es.Clone().(*equipments)
	es.array = append(es.array, equipment{id: "id2", levelId: "levelId", referenceId: "referenceId", index: 0})
	clonedEs.array[1] = equipment{id: "id3", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(
		t,
		&equipments{
			array: []Equipment{
				equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
				equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
				equipment{id: "id2", levelId: "levelId", referenceId: "referenceId", index: 0},
			},
		},
		es,
	)
	assert.Equal(
		t,
		&equipments{
			array: []Equipment{
				equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
				equipment{id: "id3", levelId: "levelId", referenceId: "referenceId", index: 0},
			},
		},
		clonedEs,
	)
}

func TestEquipmentsFuncToMaps(t *testing.T) {
	// Success
	es := &equipments{
		array: []Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		es.ToMaps(),
	)
}

func TestEquipmentsFuncNewEquipments(t *testing.T) {
	// Success
	nEs := NewEquipments(
		[]Equipment{
			equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
			equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		},
	)
	assert.Equal(
		t,
		&equipments{
			array: []Equipment{
				equipment{id: "id0", levelId: "levelId", referenceId: "referenceId", index: 0},
				equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
			},
		},
		nEs,
	)
}
