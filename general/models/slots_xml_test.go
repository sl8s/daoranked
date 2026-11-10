package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSlotsXMLFuncModels(t *testing.T) {
	// Success
	ssXML := &slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	}
	assert.Equal(
		t,
		[]SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
		ssXML.Models(),
	)
}

func TestSlotsXMLFuncSetModels(t *testing.T) {
	// Success
	ssXML := &slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	}
	ssXML.SetModels([]SlotXML{
		slotXML{index: "2", resRef: "resRef", stackSize: "1"},
		slotXML{index: "3", resRef: "resRef", stackSize: "1"},
	})
	assert.Equal(
		t,
		[]SlotXML{
			slotXML{index: "2", resRef: "resRef", stackSize: "1"},
			slotXML{index: "3", resRef: "resRef", stackSize: "1"},
		},
		ssXML.array,
	)
}

func TestSlotsXMLFuncClone(t *testing.T) {
	// Success
	ssXML := &slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	}
	clonedSsXML := ssXML.Clone().(*slotsXML)
	ssXML.array = append(ssXML.array, slotXML{index: "2", resRef: "resRef", stackSize: "1"})
	clonedSsXML.array[1] = slotXML{index: "3", resRef: "resRef", stackSize: "1"}
	assert.Equal(
		t,
		&slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				slotXML{index: "2", resRef: "resRef", stackSize: "1"},
			},
		},
		ssXML,
	)
	assert.Equal(
		t,
		&slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "3", resRef: "resRef", stackSize: "1"},
			},
		},
		clonedSsXML,
	)
}

func TestSlotsXMLFuncToMaps(t *testing.T) {
	// Success
	ssXML := &slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"-Index":     "0",
				"-ResRef":    "resRef",
				"-StackSize": "1",
			},
			{
				"-Index":     "1",
				"-ResRef":    "resRef",
				"-StackSize": "1",
			},
		},
		ssXML.ToMaps(),
	)
}

func TestSlotsXMLFuncNewSlotsXML(t *testing.T) {
	// Success
	nSsXML := NewSlotsXML(
		[]SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	)
	assert.Equal(
		t,
		&slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
			},
		},
		nSsXML,
	)
}
