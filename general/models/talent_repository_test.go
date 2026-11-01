package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentRepositoryFuncFromMap(t *testing.T) {
	// Success
	tR := &talentRepository{}
	tq := tR.FromMap(map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
	})
	assert.Equal(t,
		talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		tq,
	)
}

func TestTalentRepositoryFuncFromMaps(t *testing.T) {
	// Success
	tR := &talentRepository{}
	ts := tR.FromMaps([]map[string]any{
		{
			"id":           "id0",
			"level_id":     "levelId",
			"reference_id": "referenceId",
		},
		{
			"id":           "id1",
			"level_id":     "levelId",
			"reference_id": "referenceId",
		},
	})
	assert.Equal(
		t,
		&talents{
			array: []Talent{
				talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		ts,
	)
}

func TestTalentRepositoryFuncNewTalentRepository(t *testing.T) {
	// Success
	nTR := NewTalentRepository()
	assert.Equal(t, &talentRepository{}, nTR)
}
