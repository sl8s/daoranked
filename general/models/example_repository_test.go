package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExampleRepositoryFuncFromMap(t *testing.T) {
	// Success
	eR := &exampleRepository{}
	e := eR.FromMap(map[string]any{"id": "id1"}).(example)
	assert.Equal(t, "id1", e.id)
}

func TestExampleRepositoryFuncFromMaps(t *testing.T) {
	// Success
	eR := &exampleRepository{}
	es := eR.FromMaps([]map[string]any{
		{
			"id": "id0",
		},
		{
			"id": "id1",
		},
	}).(*examples)
	assert.Equal(
		t,
		[]Example{
			example{id: "id0"},
			example{id: "id1"},
		},
		es.array,
	)
}

func TestExampleRepositoryFuncNewExampleRepository(t *testing.T) {
	// Success
	nER := NewExampleRepository()
	_, existsExampleRepository := nER.(*exampleRepository)
	assert.True(t, existsExampleRepository)
}
