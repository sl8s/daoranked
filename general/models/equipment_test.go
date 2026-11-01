package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentFuncId(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(t, "id1", e.Id())
}

func TestEquipmentFuncLevelId(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(t, "levelId", e.LevelId())
}

func TestEquipmentFuncReferenceId(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(t, "referenceId", e.ReferenceId())
}

func TestEquipmentFuncIndex(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(t, 0, e.Index())
}

func TestEquipmentFuncClone(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	clonedE := e.Clone()
	assert.True(t, e == clonedE)
}

func TestEquipmentFuncToMap(t *testing.T) {
	// Success
	e := equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0}
	assert.Equal(t, map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
		"index":        0,
	}, e.ToMap())
}

func TestEquipmentFuncNewEquipment(t *testing.T) {
	// Success
	nE := NewEquipment("id1", "levelId", "referenceId", 0)
	assert.Equal(
		t,
		equipment{id: "id1", levelId: "levelId", referenceId: "referenceId", index: 0},
		nE,
	)
}
