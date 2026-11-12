package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExampleFuncId(t *testing.T) {
	// Success
	e := example{id: "id1"}
	assert.Equal(t, "id1", e.Id())
}

func TestExampleFuncClone(t *testing.T) {
	// Success
	e := example{id: "id1"}
	clonedE := e.Clone()
	assert.True(t, e == clonedE)
}

func TestExampleFuncToMap(t *testing.T) {
	// Success
	e := example{id: "id1"}
	assert.Equal(t, map[string]any{"id": "id1"}, e.ToMap())
}
