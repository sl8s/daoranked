package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillFuncId(t *testing.T) {
	// Success
	s := skill{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "id1", s.Id())
}

func TestSkillFuncLevelId(t *testing.T) {
	// Success
	s := skill{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "levelId", s.LevelId())
}

func TestSkillFuncReferenceId(t *testing.T) {
	// Success
	s := skill{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, "referenceId", s.ReferenceId())
}

func TestSkillFuncClone(t *testing.T) {
	// Success
	s := skill{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	clonedS := s.Clone()
	assert.True(t, s == clonedS)
}

func TestSkillFuncToMap(t *testing.T) {
	// Success
	s := skill{id: "id1", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(t, map[string]any{
		"id":           "id1",
		"level_id":     "levelId",
		"reference_id": "referenceId",
	}, s.ToMap())
}

func TestSkillFuncNewSkill(t *testing.T) {
	// Success
	nS := NewSkill("id1", "levelId", "referenceId")
	assert.Equal(
		t,
		skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		nS,
	)
}
