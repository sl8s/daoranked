package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationRepositoryFuncFromMap(t *testing.T) {
	// Success
	sR := &specializationRepository{}
	s := sR.FromMap(map[string]any{
		"id":           "id1",
		"character_id": "characterId",
		"reference_id": "referenceId",
	})
	assert.Equal(t,
		specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		s,
	)
}

func TestSpecializationRepositoryFuncFromMaps(t *testing.T) {
	// Success
	sR := &specializationRepository{}
	ss := sR.FromMaps([]map[string]any{
		{
			"id":           "id0",
			"character_id": "characterId",
			"reference_id": "referenceId",
		},
		{
			"id":           "id1",
			"character_id": "characterId",
			"reference_id": "referenceId",
		},
	})
	assert.Equal(
		t,
		&specializations{
			array: []Specialization{
				specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
				specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
			},
		},
		ss,
	)
}

func TestSpecializationRepositoryFuncNewSpecializationRepository(t *testing.T) {
	// Success
	nSR := NewSpecializationRepository()
	assert.Equal(t, &specializationRepository{}, nSR)
}
