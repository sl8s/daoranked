package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExamplesFuncModels(t *testing.T) {
	// Success
	es := &examples{
		array: []Example{
			example{id: "id0"},
			example{id: "id1"},
		},
	}
	assert.Equal(
		t,
		[]Example{
			example{id: "id0"},
			example{id: "id1"},
		},
		es.Models(),
	)
}

func TestExamplesFuncSetModels(t *testing.T) {
	// Success
	es := &examples{
		array: []Example{
			example{id: "id0"},
			example{id: "id1"},
		},
	}
	es.SetModels([]Example{
		example{id: "id2"},
		example{id: "id3"},
	})
	assert.Equal(
		t,
		[]Example{
			example{id: "id2"},
			example{id: "id3"},
		},
		es.array,
	)
}

func TestExamplesFuncClone(t *testing.T) {
	// Success
	es := &examples{
		array: []Example{
			example{id: "id0"},
			example{id: "id1"},
		},
	}
	clonedEs := es.Clone().(*examples)
	es.array = append(es.array, example{id: "id2"})
	clonedEs.array[1] = example{id: "id3"}
	assert.Equal(
		t,
		&examples{
			array: []Example{
				example{id: "id0"},
				example{id: "id1"},
				example{id: "id2"},
			},
		},
		es,
	)
	assert.Equal(
		t,
		&examples{
			array: []Example{
				example{id: "id0"},
				example{id: "id3"},
			},
		},
		clonedEs,
	)
}

func TestExamplesFuncToMaps(t *testing.T) {
	// Success
	es := &examples{
		array: []Example{
			example{id: "id0"},
			example{id: "id1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"id": "id0",
			},
			{
				"id": "id1",
			},
		},
		es.ToMaps(),
	)
}

func TestExamplesFuncNewExamples(t *testing.T) {
	// Success
	es := NewExamples(
		[]Example{
			example{id: "id0"},
			example{id: "id1"},
		},
	)
	assert.Equal(
		t,
		&examples{
			array: []Example{
				example{id: "id0"},
				example{id: "id1"},
			},
		},
		es,
	)
}
