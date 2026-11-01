package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestJsonipRepositoryFuncFromMap(t *testing.T) {
	// Success
	jR := &jsonipRepository{}
	j := jR.FromMap(map[string]any{"ip": "id1"})
	assert.Equal(t,
		jsonip{ip: "id1"},
		j,
	)
}

func TestJsonipRepositoryFuncFromMaps(t *testing.T) {
	// Success
	jR := &jsonipRepository{}
	js := jR.FromMaps([]map[string]any{
		{
			"ip": "id0",
		},
		{
			"ip": "id1",
		},
	})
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

func TestJsonipRepositoryFuncNewJsonipRepository(t *testing.T) {
	// Success
	nJR := NewJsonipRepository()
	assert.Equal(t, &jsonipRepository{}, nJR)
}
