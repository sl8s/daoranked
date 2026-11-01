package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCoincidenceRepositoryFuncFromMap(t *testing.T) {
	// Success
	cR := &coincidenceRepository{}
	c := cR.FromMap(map[string]any{"has_matched": false})
	assert.Equal(t,
		coincidence{hasMatched: false},
		c,
	)
}

func TestCoincidenceRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cR := &coincidenceRepository{}
	cs := cR.FromMaps([]map[string]any{
		{
			"has_matched": false,
		},
		{
			"has_matched": true,
		},
	})
	assert.Equal(
		t,
		&coincidences{
			array: []Coincidence{
				coincidence{hasMatched: false},
				coincidence{hasMatched: true},
			},
		},
		cs,
	)
}

func TestCoincidenceRepositoryFuncNewCoincidenceRepository(t *testing.T) {
	// Success
	nCR := NewCoincidenceRepository()
	assert.Equal(t, &coincidenceRepository{}, nCR)
}
