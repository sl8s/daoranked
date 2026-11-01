package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalXMLFuncId(t *testing.T) {
	// Success
	tXML := talXML{id: 1}
	assert.Equal(t, "1", tXML.Id())
}

func TestTalXMLFuncIntId(t *testing.T) {
	// Success
	tXML := talXML{id: 1}
	assert.Equal(t, 1, tXML.IntId())
}

func TestTalXMLFuncClone(t *testing.T) {
	// Success
	tXML := talXML{id: 1}
	clonedTXML := tXML.Clone()
	assert.True(t, tXML == clonedTXML)
}

func TestTalXMLFuncToMap(t *testing.T) {
	// Success
	tXML := talXML{id: 1}
	assert.Equal(t, map[string]any{"-ID": 1}, tXML.ToMap())
}

func TestTalXMLFuncNewTalXML(t *testing.T) {
	// Success
	nTXML := NewTalXML(1)
	assert.Equal(
		t,
		talXML{id: 1},
		nTXML,
	)
}
