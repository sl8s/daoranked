package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestVersionFuncId(t *testing.T) {
	// Success
	v := version{str: "id1"}
	assert.Equal(t, "id1", v.Id())
}

func TestVersionFuncStr(t *testing.T) {
	// Success
	v := version{str: "id1"}
	assert.Equal(t, "id1", v.Str())
}

func TestVersionFuncClone(t *testing.T) {
	// Success
	v := version{str: "id1"}
	clonedV := v.Clone()
	assert.True(t, v == clonedV)
}

func TestVersionFuncToMap(t *testing.T) {
	// Success
	v := version{str: "id1"}
	assert.Equal(t, map[string]any{"version": "id1"}, v.ToMap())
}

func TestVersionFuncNewVersion(t *testing.T) {
	// Success
	nV := NewVersion("id1")
	assert.Equal(
		t,
		version{str: "id1"},
		nV,
	)
}
