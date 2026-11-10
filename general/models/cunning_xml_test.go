package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCunningXMLFuncId(t *testing.T) {
	// Success
	cXML := cunningXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", cXML.Id())
}

func TestCunningXMLFuncBase(t *testing.T) {
	// Success
	cXML := cunningXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", cXML.Base())
}

func TestCunningXMLFuncModifier(t *testing.T) {
	// Success
	cXML := cunningXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", cXML.Modifier())
}

func TestCunningXMLFuncClone(t *testing.T) {
	// Success
	cXML := cunningXML{base: "0", modifier: "2"}
	clonedCXML := cXML.Clone()
	assert.True(t, cXML == clonedCXML)
}

func TestCunningXMLFuncToMap(t *testing.T) {
	// Success
	cXML := cunningXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, cXML.ToMap())
}

func TestCunningXMLFuncNewCunningXML(t *testing.T) {
	// Success
	nCXML := NewCunningXML("0", "2")
	assert.Equal(
		t,
		cunningXML{base: "0", modifier: "2"},
		nCXML,
	)
}
