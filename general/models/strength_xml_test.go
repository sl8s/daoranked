package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestStrengthXMLFuncId(t *testing.T) {
	// Success
	sXML := strengthXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", sXML.Id())
}

func TestStrengthXMLFuncBase(t *testing.T) {
	// Success
	sXML := strengthXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", sXML.Base())
}

func TestStrengthXMLFuncModifier(t *testing.T) {
	// Success
	sXML := strengthXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", sXML.Modifier())
}

func TestStrengthXMLFuncClone(t *testing.T) {
	// Success
	sXML := strengthXML{base: "0", modifier: "2"}
	clonedSXML := sXML.Clone()
	assert.True(t, sXML == clonedSXML)
}

func TestStrengthXMLFuncToMap(t *testing.T) {
	// Success
	sXML := strengthXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, sXML.ToMap())
}

func TestStrengthXMLFuncNewStrengthXML(t *testing.T) {
	// Success
	nSXML := NewStrengthXML("0", "2")
	assert.Equal(
		t,
		strengthXML{base: "0", modifier: "2"},
		nSXML,
	)
}
