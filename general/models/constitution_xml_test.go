package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestConstitutionXMLFuncId(t *testing.T) {
	// Success
	cXML := constitutionXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", cXML.Id())
}

func TestConstitutionXMLFuncBase(t *testing.T) {
	// Success
	cXML := constitutionXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", cXML.Base())
}

func TestConstitutionXMLFuncModifier(t *testing.T) {
	// Success
	cXML := constitutionXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", cXML.Modifier())
}

func TestConstitutionXMLFuncClone(t *testing.T) {
	// Success
	cXML := constitutionXML{base: "0", modifier: "2"}
	clonedCXML := cXML.Clone()
	assert.True(t, cXML == clonedCXML)
}

func TestConstitutionXMLFuncToMap(t *testing.T) {
	// Success
	cXML := constitutionXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, cXML.ToMap())
}

func TestConstitutionXMLFuncNewConstitutionXML(t *testing.T) {
	// Success
	nCXML := NewConstitutionXML("0", "2")
	assert.Equal(
		t,
		constitutionXML{base: "0", modifier: "2"},
		nCXML,
	)
}
