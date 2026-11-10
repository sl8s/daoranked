package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestDexterityXMLFuncId(t *testing.T) {
	// Success
	dXML := dexterityXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", dXML.Id())
}

func TestDexterityXMLFuncBase(t *testing.T) {
	// Success
	dXML := dexterityXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", dXML.Base())
}

func TestDexterityXMLFuncModifier(t *testing.T) {
	// Success
	dXML := dexterityXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", dXML.Modifier())
}

func TestDexterityXMLFuncClone(t *testing.T) {
	// Success
	dXML := dexterityXML{base: "0", modifier: "2"}
	clonedDXML := dXML.Clone()
	assert.True(t, dXML == clonedDXML)
}

func TestDexterityXMLFuncToMap(t *testing.T) {
	// Success
	dXML := dexterityXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, dXML.ToMap())
}

func TestDexterityXMLFuncNewDexterityXML(t *testing.T) {
	// Success
	nDXML := NewDexterityXML("0", "2")
	assert.Equal(
		t,
		dexterityXML{base: "0", modifier: "2"},
		nDXML,
	)
}
