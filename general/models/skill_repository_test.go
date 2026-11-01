package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillRepositoryFuncFromMap(t *testing.T) {
	// Success
	sR := &skillRepository{}
	s := sR.FromMap(map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
	})
	assert.Equal(t,
		skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		s,
	)
}

func TestSkillRepositoryFuncFromMaps(t *testing.T) {
	// Success
	sR := &skillRepository{}
	ss := sR.FromMaps([]map[string]any{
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
		&skills{
			array: []Skill{
				skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		ss,
	)
}

func TestSkillRepositoryFuncNewSkillRepository(t *testing.T) {
	// Success
	nSR := NewSkillRepository()
	assert.Equal(t, &skillRepository{}, nSR)
}
