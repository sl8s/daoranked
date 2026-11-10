package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMagicXMLFuncId(t *testing.T) {
	// Success
	mXML := magicXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", mXML.Id())
}

func TestMagicXMLFuncBase(t *testing.T) {
	// Success
	mXML := magicXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", mXML.Base())
}

func TestMagicXMLFuncModifier(t *testing.T) {
	// Success
	mXML := magicXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", mXML.Modifier())
}

func TestMagicXMLFuncClone(t *testing.T) {
	// Success
	mXML := magicXML{base: "0", modifier: "2"}
	clonedMXML := mXML.Clone()
	assert.True(t, mXML == clonedMXML)
}

func TestMagicXMLFuncToMap(t *testing.T) {
	// Success
	mXML := magicXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, mXML.ToMap())
}

func TestMagicXMLFuncNewMagicXML(t *testing.T) {
	// Success
	nMXML := NewMagicXML("0", "2")
	assert.Equal(
		t,
		magicXML{base: "0", modifier: "2"},
		nMXML,
	)
}
