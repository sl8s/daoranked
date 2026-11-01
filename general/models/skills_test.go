package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillsFuncModels(t *testing.T) {
	// Success
	ss := &skills{
		array: []Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	assert.Equal(
		t,
		[]Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
		ss.Models(),
	)
}

func TestSkillsFuncSetModels(t *testing.T) {
	// Success
	ss := &skills{
		array: []Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	ss.SetModels([]Skill{
		skill{id: "id2", levelId: "levelId", referenceId: "referenceId"},
		skill{id: "id3", levelId: "levelId", referenceId: "referenceId"},
	})
	assert.Equal(
		t,
		[]Skill{
			skill{id: "id2", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id3", levelId: "levelId", referenceId: "referenceId"},
		},
		ss.array,
	)
}

func TestSkillsFuncClone(t *testing.T) {
	// Success
	ss := &skills{
		array: []Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	clonedSs := ss.Clone().(*skills)
	ss.array = append(ss.array, skill{id: "id2", levelId: "levelId", referenceId: "referenceId"})
	clonedSs.array[1] = skill{id: "id3", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(
		t,
		&skills{
			array: []Skill{
				skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
				skill{id: "id2", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		ss,
	)
	assert.Equal(
		t,
		&skills{
			array: []Skill{
				skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				skill{id: "id3", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		clonedSs,
	)
}

func TestSkillsFuncToMaps(t *testing.T) {
	// Success
	ss := &skills{
		array: []Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		ss.ToMaps(),
	)
}

func TestSkillsFuncNewSkills(t *testing.T) {
	// Success
	nSs := NewSkills(
		[]Skill{
			skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	)
	assert.Equal(
		t,
		&skills{
			array: []Skill{
				skill{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				skill{id: "id1", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		nSs,
	)
}
