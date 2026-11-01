package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationsFuncModels(t *testing.T) {
	// Success
	ss := &specializations{
		array: []Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
	}
	assert.Equal(
		t,
		[]Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
		ss.Models(),
	)
}

func TestSpecializationsFuncSetModels(t *testing.T) {
	// Success
	ss := &specializations{
		array: []Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
	}
	ss.SetModels([]Specialization{
		specialization{id: "id2", characterId: "characterId", referenceId: "referenceId"},
		specialization{id: "id3", characterId: "characterId", referenceId: "referenceId"},
	})
	assert.Equal(
		t,
		[]Specialization{
			specialization{id: "id2", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id3", characterId: "characterId", referenceId: "referenceId"},
		},
		ss.array,
	)
}

func TestSpecializationsFuncClone(t *testing.T) {
	// Success
	ss := &specializations{
		array: []Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
	}
	clonedSs := ss.Clone().(*specializations)
	ss.array = append(ss.array, specialization{id: "id2", characterId: "characterId", referenceId: "referenceId"})
	clonedSs.array[1] = specialization{id: "id3", characterId: "characterId", referenceId: "referenceId"}
	assert.Equal(
		t,
		&specializations{
			array: []Specialization{
				specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
				specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
				specialization{id: "id2", characterId: "characterId", referenceId: "referenceId"},
			},
		},
		ss,
	)
	assert.Equal(
		t,
		&specializations{
			array: []Specialization{
				specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
				specialization{id: "id3", characterId: "characterId", referenceId: "referenceId"},
			},
		},
		clonedSs,
	)
}

func TestSpecializationsFuncToMaps(t *testing.T) {
	// Success
	ss := &specializations{
		array: []Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		ss.ToMaps(),
	)
}

func TestSpecializationsFuncNewSpecializations(t *testing.T) {
	// Success
	nSs := NewSpecializations(
		[]Specialization{
			specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
			specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
		},
	)
	assert.Equal(
		t,
		&specializations{
			array: []Specialization{
				specialization{id: "id0", characterId: "characterId", referenceId: "referenceId"},
				specialization{id: "id1", characterId: "characterId", referenceId: "referenceId"},
			},
		},
		nSs,
	)
}
