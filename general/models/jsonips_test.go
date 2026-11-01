package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestJsonipsFuncModels(t *testing.T) {
	// Success
	js := &jsonips{
		array: []Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
	}
	assert.Equal(
		t,
		[]Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
		js.Models(),
	)
}

func TestJsonipsFuncSetModels(t *testing.T) {
	// Success
	js := &jsonips{
		array: []Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
	}
	js.SetModels([]Jsonip{
		jsonip{ip: "id2"},
		jsonip{ip: "id3"},
	})
	assert.Equal(
		t,
		[]Jsonip{
			jsonip{ip: "id2"},
			jsonip{ip: "id3"},
		},
		js.array,
	)
}

func TestJsonipsFuncClone(t *testing.T) {
	// Success
	js := &jsonips{
		array: []Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
	}
	clonedJs := js.Clone().(*jsonips)
	js.array = append(js.array, jsonip{ip: "id2"})
	clonedJs.array[1] = jsonip{ip: "id3"}
	assert.Equal(
		t,
		&jsonips{
			array: []Jsonip{
				jsonip{ip: "id0"},
				jsonip{ip: "id1"},
				jsonip{ip: "id2"},
			},
		},
		js,
	)
	assert.Equal(
		t,
		&jsonips{
			array: []Jsonip{
				jsonip{ip: "id0"},
				jsonip{ip: "id3"},
			},
		},
		clonedJs,
	)
}

func TestJsonipsFuncToMaps(t *testing.T) {
	// Success
	js := &jsonips{
		array: []Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"ip": "id0",
			},
			{
				"ip": "id1",
			},
		},
		js.ToMaps(),
	)
}

func TestJsonipsFuncNewJsonips(t *testing.T) {
	// Success
	js := NewJsonips(
		[]Jsonip{
			jsonip{ip: "id0"},
			jsonip{ip: "id1"},
		},
	)
	assert.Equal(
		t,
		&jsonips{
			array: []Jsonip{
				jsonip{ip: "id0"},
				jsonip{ip: "id1"},
			},
		},
		js,
	)
}
