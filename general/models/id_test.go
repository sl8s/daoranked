package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestIdFuncId(t *testing.T) {
	// Success
	i := id{str: "id1"}
	assert.Equal(t, "id1", i.Id())
}

func TestIdFuncStr(t *testing.T) {
	// Success
	i := id{str: "id1"}
	assert.Equal(t, "id1", i.Str())
}

func TestIdFuncClone(t *testing.T) {
	// Success
	i := id{str: "id1"}
	clonedI := i.Clone()
	assert.True(t, i == clonedI)
}

func TestIdFuncToMap(t *testing.T) {
	// Success
	i := id{str: "id1"}
	assert.Equal(t, map[string]any{"id": "id1"}, i.ToMap())
}

func TestIdFuncNewId(t *testing.T) {
	// Success
	nI := NewId("id1")
	assert.Equal(
		t,
		id{str: "id1"},
		nI,
	)
}
