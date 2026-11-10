package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquippedItemsXMLFuncId(t *testing.T) {
	// Success
	eIXML := equippedItemsXML{
		slotsXML: &slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
			},
		},
	}
	assert.Equal(t, "", eIXML.Id())
}

func TestEquippedItemsXMLFuncSlotsXML(t *testing.T) {
	// Success
	eIXML := equippedItemsXML{
		slotsXML: &slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
			},
		},
	}
	assert.Equal(t, &slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	}, eIXML.SlotsXML())
}

func TestEquippedItemsXMLFuncClone(t *testing.T) {
	// Success
	eIXML := equippedItemsXML{
		slotsXML: &slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
			},
		},
	}
	clonedEIXML := eIXML.Clone()
	assert.Equal(
		t,
		equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
		eIXML,
	)
	assert.Equal(
		t,
		equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
		clonedEIXML,
	)
}

func TestEquippedItemsXMLFuncToMap(t *testing.T) {
	// Success
	eIXML := equippedItemsXML{
		slotsXML: &slotsXML{
			array: []SlotXML{
				slotXML{index: "0", resRef: "resRef", stackSize: "1"},
				slotXML{index: "1", resRef: "resRef", stackSize: "1"},
			},
		},
	}
	assert.Equal(t, map[string]any{
		"Slot": []map[string]any{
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
	}, eIXML.ToMap())
}

func TestEquippedItemsXMLFuncNewEquippedItemsXML(t *testing.T) {
	// Success
	nEIXML := NewEquippedItemsXML(&slotsXML{
		array: []SlotXML{
			slotXML{index: "0", resRef: "resRef", stackSize: "1"},
			slotXML{index: "1", resRef: "resRef", stackSize: "1"},
		},
	},
	)
	assert.Equal(
		t,
		equippedItemsXML{
			slotsXML: &slotsXML{
				array: []SlotXML{
					slotXML{index: "0", resRef: "resRef", stackSize: "1"},
					slotXML{index: "1", resRef: "resRef", stackSize: "1"},
				},
			},
		},
		nEIXML,
	)
}
