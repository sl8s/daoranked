package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestQuantityRepositoryFuncFromMap(t *testing.T) {
	// Success
	qR := &quantityRepository{}
	q := qR.FromMap(map[string]any{"number": 1})
	assert.Equal(t,
		quantity{number: 1},
		q,
	)
}

func TestQuantityRepositoryFuncFromMaps(t *testing.T) {
	// Success
	qR := &quantityRepository{}
	qs := qR.FromMaps([]map[string]any{
		{
			"number": 0,
		},
		{
			"number": 1,
		},
	})
	assert.Equal(
		t,
		&quantitys{
			array: []Quantity{
				quantity{number: 0},
				quantity{number: 1},
			},
		},
		qs,
	)
}

func TestQuantityRepositoryFuncNewQuantityRepository(t *testing.T) {
	// Success
	nQR := NewQuantityRepository()
	assert.Equal(t, &quantityRepository{}, nQR)
}
