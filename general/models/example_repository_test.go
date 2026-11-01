package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExampleRepositoryFuncFromMap(t *testing.T) {
	// Success
	eR := &exampleRepository{}
	e := eR.FromMap(map[string]any{"id": "id1"})
	assert.Equal(t,
		example{id: "id1"},
		e,
	)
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
	})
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

func TestExampleRepositoryFuncNewExampleRepository(t *testing.T) {
	// Success
	nER := NewExampleRepository()
	assert.Equal(t, &exampleRepository{}, nER)
}
