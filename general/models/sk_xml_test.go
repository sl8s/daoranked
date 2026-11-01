package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkXMLFuncId(t *testing.T) {
	// Success
	sXML := skXML{id: 1}
	assert.Equal(t, "1", sXML.Id())
}

func TestSkXMLFuncIntId(t *testing.T) {
	// Success
	sXML := skXML{id: 1}
	assert.Equal(t, 1, sXML.IntId())
}

func TestSkXMLFuncClone(t *testing.T) {
	// Success
	sXML := skXML{id: 1}
	clonedSXML := sXML.Clone()
	assert.True(t, sXML == clonedSXML)
}

func TestSkXMLFuncToMap(t *testing.T) {
	// Success
	sXML := skXML{id: 1}
	assert.Equal(t, map[string]any{"-ID": 1}, sXML.ToMap())
}

func TestSkXMLFuncNewSkXML(t *testing.T) {
	// Success
	nSXML := NewSkXML(1)
	assert.Equal(
		t,
		skXML{id: 1},
		nSXML,
	)
}
