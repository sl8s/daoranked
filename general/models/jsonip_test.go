package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestJsonipFuncId(t *testing.T) {
	// Success
	j := jsonip{ip: "id1"}
	assert.Equal(t, "id1", j.Id())
}

func TestJsonipFuncIp(t *testing.T) {
	// Success
	j := jsonip{ip: "id1"}
	assert.Equal(t, "id1", j.Ip())
}

func TestJsonipFuncClone(t *testing.T) {
	// Success
	j := jsonip{ip: "id1"}
	clonedJ := j.Clone()
	assert.True(t, j == clonedJ)
}

func TestJsonipFuncToMap(t *testing.T) {
	// Success
	j := jsonip{ip: "id1"}
	assert.Equal(t, map[string]any{"ip": "id1"}, j.ToMap())
}

func TestJsonipFuncNewJsonip(t *testing.T) {
	// Success
	nJ := NewJsonip("id1")
	assert.Equal(
		t,
		jsonip{ip: "id1"},
		nJ,
	)
}
