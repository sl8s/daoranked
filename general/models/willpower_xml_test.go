package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestWillpowerXMLFuncId(t *testing.T) {
	// Success
	wXML := willpowerXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", wXML.Id())
}

func TestWillpowerXMLFuncBase(t *testing.T) {
	// Success
	wXML := willpowerXML{base: "0", modifier: "2"}
	assert.Equal(t, "0", wXML.Base())
}

func TestWillpowerXMLFuncModifier(t *testing.T) {
	// Success
	wXML := willpowerXML{base: "0", modifier: "2"}
	assert.Equal(t, "2", wXML.Modifier())
}

func TestWillpowerXMLFuncClone(t *testing.T) {
	// Success
	wXML := willpowerXML{base: "0", modifier: "2"}
	clonedWXML := wXML.Clone()
	assert.True(t, wXML == clonedWXML)
}

func TestWillpowerXMLFuncToMap(t *testing.T) {
	// Success
	wXML := willpowerXML{base: "0", modifier: "2"}
	assert.Equal(t, map[string]any{
		"-Base":     "0",
		"-Modifier": "2",
	}, wXML.ToMap())
}

func TestWillpowerXMLFuncNewWillpowerXML(t *testing.T) {
	// Success
	nWXML := NewWillpowerXML("0", "2")
	assert.Equal(
		t,
		willpowerXML{base: "0", modifier: "2"},
		nWXML,
	)
}
