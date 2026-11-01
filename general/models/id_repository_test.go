package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestIdRepositoryFuncFromMap(t *testing.T) {
	// Success
	iR := &idRepository{}
	i := iR.FromMap(map[string]any{"id": "id1"})
	assert.Equal(t,
		id{str: "id1"},
		i,
	)
}

func TestIdRepositoryFuncFromMaps(t *testing.T) {
	// Success
	iR := &idRepository{}
	is := iR.FromMaps([]map[string]any{
		{
			"id": "id0",
		},
		{
			"id": "id1",
		},
	}).(*ids)
	assert.Equal(
		t,
		&ids{
			array: []Id{
				id{str: "id0"},
				id{str: "id1"},
			},
		},
		is,
	)
}

func TestIdRepositoryFuncNewIdRepository(t *testing.T) {
	// Success
	nIR := NewIdRepository()
	assert.Equal(t, &idRepository{}, nIR)
}
