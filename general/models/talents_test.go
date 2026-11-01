package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentsFuncModels(t *testing.T) {
	// Success
	ts := &talents{
		array: []Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	assert.Equal(
		t,
		[]Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
		ts.Models(),
	)
}

func TestTalentsFuncSetModels(t *testing.T) {
	// Success
	ts := &talents{
		array: []Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	ts.SetModels([]Talent{
		talent{id: "id2", levelId: "levelId", referenceId: "referenceId"},
		talent{id: "id3", levelId: "levelId", referenceId: "referenceId"},
	})
	assert.Equal(
		t,
		[]Talent{
			talent{id: "id2", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id3", levelId: "levelId", referenceId: "referenceId"},
		},
		ts.array,
	)
}

func TestTalentsFuncClone(t *testing.T) {
	// Success
	ts := &talents{
		array: []Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	}
	clonedTs := ts.Clone().(*talents)
	ts.array = append(ts.array, talent{id: "id2", levelId: "levelId", referenceId: "referenceId"})
	clonedTs.array[1] = talent{id: "id3", levelId: "levelId", referenceId: "referenceId"}
	assert.Equal(
		t,
		&talents{
			array: []Talent{
				talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
				talent{id: "id2", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		ts,
	)
	assert.Equal(
		t,
		&talents{
			array: []Talent{
				talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				talent{id: "id3", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		clonedTs,
	)
}

func TestTalentsFuncToMaps(t *testing.T) {
	// Success
	ts := &talents{
		array: []Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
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
		ts.ToMaps(),
	)
}

func TestTalentsFuncNewTalents(t *testing.T) {
	// Success
	nTs := NewTalents(
		[]Talent{
			talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
			talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
		},
	)
	assert.Equal(
		t,
		&talents{
			array: []Talent{
				talent{id: "id0", levelId: "levelId", referenceId: "referenceId"},
				talent{id: "id1", levelId: "levelId", referenceId: "referenceId"},
			},
		},
		nTs,
	)
}
