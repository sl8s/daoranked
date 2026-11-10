package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSlotXMLFuncId(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	assert.Equal(t, "1", sXML.Id())
}

func TestSlotXMLFuncIndex(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	assert.Equal(t, "1", sXML.Index())
}

func TestSlotXMLFuncResRef(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	assert.Equal(t, "resRef", sXML.ResRef())
}

func TestSlotXMLFuncStackSize(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	assert.Equal(t, "1", sXML.StackSize())
}

func TestSlotXMLFuncClone(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	clonedSXML := sXML.Clone()
	assert.True(t, sXML == clonedSXML)
}

func TestSlotXMLFuncToMap(t *testing.T) {
	// Success
	sXML := slotXML{index: "1", resRef: "resRef", stackSize: "1"}
	assert.Equal(t, map[string]any{
		"-Index":     "1",
		"-ResRef":    "resRef",
		"-StackSize": "1",
	}, sXML.ToMap())
}

func TestSlotXMLFuncNewSlotXML(t *testing.T) {
	// Success
	nSXML := NewSlotXML("1", "resRef", "1")
	assert.Equal(
		t,
		slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		nSXML,
	)
}
