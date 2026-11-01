package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestIdsFuncModels(t *testing.T) {
	// Success
	is := &ids{
		array: []Id{
			id{str: "id0"},
			id{str: "id1"},
		},
	}
	assert.Equal(
		t,
		[]Id{
			id{str: "id0"},
			id{str: "id1"},
		},
		is.Models(),
	)
}

func TestIdsFuncSetModels(t *testing.T) {
	// Success
	is := &ids{
		array: []Id{
			id{str: "id0"},
			id{str: "id1"},
		},
	}
	is.SetModels([]Id{
		id{str: "id2"},
		id{str: "id3"},
	})
	assert.Equal(
		t,
		[]Id{
			id{str: "id2"},
			id{str: "id3"},
		},
		is.array,
	)
}

func TestIdsFuncClone(t *testing.T) {
	// Success
	is := &ids{
		array: []Id{
			id{str: "id0"},
			id{str: "id1"},
		},
	}
	clonedIs := is.Clone().(*ids)
	is.array = append(is.array, id{str: "id2"})
	clonedIs.array[1] = id{str: "id3"}
	assert.Equal(
		t,
		&ids{
			array: []Id{
				id{str: "id0"},
				id{str: "id1"},
				id{str: "id2"},
			},
		},
		is,
	)
	assert.Equal(
		t,
		&ids{
			array: []Id{
				id{str: "id0"},
				id{str: "id3"},
			},
		},
		clonedIs,
	)
}

func TestIdsFuncToMaps(t *testing.T) {
	// Success
	is := &ids{
		array: []Id{
			id{str: "id0"},
			id{str: "id1"},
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
		is.ToMaps(),
	)
}

func TestIdsFuncNewIds(t *testing.T) {
	// Success
	nIs := NewIds(
		[]Id{
			id{str: "id0"},
			id{str: "id1"},
		},
	)
	assert.Equal(
		t,
		&ids{
			array: []Id{
				id{str: "id0"},
				id{str: "id1"},
			},
		},
		nIs,
	)
}
