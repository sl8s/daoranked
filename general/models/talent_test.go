package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentFuncId(t *testing.T) {
	// Success
	tq := talent{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "id1", tq.Id())
}

func TestTalentFuncLevelId(t *testing.T) {
	// Success
	tq := talent{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "levelId", tq.LevelId())
}

func TestTalentFuncReferenceId(t *testing.T) {
	// Success
	tq := talent{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "referenceId", tq.ReferenceId())
}

func TestTalentFuncClone(t *testing.T) {
	// Success
	tq := talent{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	clonedTq := tq.Clone()
	assert.True(t, tq == clonedTq)
}

func TestTalentFuncToMap(t *testing.T) {
	// Success
	tq := talent{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
	}, tq.ToMap())
}

func TestTalentFuncNewTalent(t *testing.T) {
	// Success
	nT := NewTalent("id1", "levelId", "referenceId")
	assert.Equal(
		t,
		talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		nT,
	)
}
