package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCoincidencesFuncModels(t *testing.T) {
	// Success
	cs := &coincidences{
		array: []Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
	}
	assert.Equal(
		t,
		[]Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
		cs.Models(),
	)
}

func TestCoincidencesFuncSetModels(t *testing.T) {
	// Success
	cs := &coincidences{
		array: []Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
	}
	cs.SetModels([]Coincidence{
		coincidence{hasMatched: true},
		coincidence{hasMatched: true},
	})
	assert.Equal(
		t,
		[]Coincidence{
			coincidence{hasMatched: true},
			coincidence{hasMatched: true},
		},
		cs.array,
	)
}

func TestCoincidencesFuncClone(t *testing.T) {
	// Success
	cs := &coincidences{
		array: []Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
	}
	clonedCs := cs.Clone().(*coincidences)
	cs.array = append(cs.array, coincidence{hasMatched: true})
	clonedCs.array[1] = coincidence{hasMatched: false}
	assert.Equal(
		t,
		&coincidences{
			array: []Coincidence{
				coincidence{hasMatched: false},
				coincidence{hasMatched: true},
				coincidence{hasMatched: true},
			},
		},
		cs,
	)
	assert.Equal(
		t,
		&coincidences{
			array: []Coincidence{
				coincidence{hasMatched: false},
				coincidence{hasMatched: false},
			},
		},
		clonedCs,
	)
}

func TestCoincidencesFuncToMaps(t *testing.T) {
	// Success
	cs := &coincidences{
		array: []Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"has_matched": false,
			},
			{
				"has_matched": true,
			},
		},
		cs.ToMaps(),
	)
}

func TestCoincidencesFuncNewCoincidences(t *testing.T) {
	// Success
	nCs := NewCoincidences(
		[]Coincidence{
			coincidence{hasMatched: false},
			coincidence{hasMatched: true},
		},
	)
	assert.Equal(
		t,
		&coincidences{
			array: []Coincidence{
				coincidence{hasMatched: false},
				coincidence{hasMatched: true},
			},
		},
		nCs,
	)
}
