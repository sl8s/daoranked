package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationFuncId(t *testing.T) {
	// Success
	s := specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"}
	assert.Equal(t, "id1", s.Id())
}

func TestSpecializationFuncCharacterId(t *testing.T) {
	// Success
	s := specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"}
	assert.Equal(t, "characterId", s.CharacterId())
}

func TestSpecializationFuncReferenceId(t *testing.T) {
	// Success
	s := specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"}
	assert.Equal(t, "referenceId", s.ReferenceId())
}

func TestSpecializationFuncClone(t *testing.T) {
	// Success
	s := specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"}
	clonedS := s.Clone()
	assert.True(t, s == clonedS)
}

func TestSpecializationFuncToMap(t *testing.T) {
	// Success
	s := specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"}
	assert.Equal(t, map[string]any{
		"id":           "id1",
		"character_id": "characterId",
		"reference_id": "referenceId",
	}, s.ToMap())
}

func TestSpecializationFuncNewSpecialization(t *testing.T) {
	// Success
	nS := NewSpecialization("id1", "characterId", "referenceId")
	assert.Equal(
		t,
		specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		nS,
	)
}
