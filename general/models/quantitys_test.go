package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestQuantitysFuncModels(t *testing.T) {
	// Success
	qs := &quantitys{
		array: []Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
	}
	assert.Equal(
		t,
		[]Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
		qs.Models(),
	)
}

func TestQuantitysFuncSetModels(t *testing.T) {
	// Success
	qs := &quantitys{
		array: []Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
	}
	qs.SetModels([]Quantity{
		quantity{number: 2},
		quantity{number: 3},
	})
	assert.Equal(
		t,
		[]Quantity{
			quantity{number: 2},
			quantity{number: 3},
		},
		qs.array,
	)
}

func TestQuantitysFuncClone(t *testing.T) {
	// Success
	qs := &quantitys{
		array: []Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
	}
	clonedQs := qs.Clone().(*quantitys)
	qs.array = append(qs.array, quantity{number: 2})
	clonedQs.array[1] = quantity{number: 3}
	assert.Equal(
		t,
		&quantitys{
			array: []Quantity{
				quantity{number: 0},
				quantity{number: 1},
				quantity{number: 2},
			},
		},
		qs,
	)
	assert.Equal(
		t,
		&quantitys{
			array: []Quantity{
				quantity{number: 0},
				quantity{number: 3},
			},
		},
		clonedQs,
	)
}

func TestQuantitysFuncToMaps(t *testing.T) {
	// Success
	qs := &quantitys{
		array: []Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"number": 0,
			},
			{
				"number": 1,
			},
		},
		qs.ToMaps(),
	)
}

func TestQuantitysFuncNewQuantitys(t *testing.T) {
	// Success
	nQs := NewQuantitys(
		[]Quantity{
			quantity{number: 0},
			quantity{number: 1},
		},
	)
	assert.Equal(
		t,
		&quantitys{
			array: []Quantity{
				quantity{number: 0},
				quantity{number: 1},
			},
		},
		nQs,
	)
}
