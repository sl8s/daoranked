package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EquippedItemsXML interface {
	smvgo.IModel
	SlotsXML() SlotsXML[SlotXML]
	final()
}

type equippedItemsXML struct {
	slotsXML SlotsXML[SlotXML]
}

func (eIXML equippedItemsXML) Id() string {
	return ""
}

func (eIXML equippedItemsXML) SlotsXML() SlotsXML[SlotXML] {
	return eIXML.slotsXML
}

func (eIXML equippedItemsXML) Clone() smvgo.IModel {
	return equippedItemsXML{
		slotsXML: eIXML.slotsXML.Clone().(SlotsXML[SlotXML]),
	}
}

func (eIXML equippedItemsXML) ToMap() map[string]any {
	return map[string]any{
		"Slot": eIXML.slotsXML.ToMaps(),
	}
}

func (eIXML equippedItemsXML) final() {
}

func NewEquippedItemsXML(slotsXML SlotsXML[SlotXML]) EquippedItemsXML {
	return equippedItemsXML{
		slotsXML: slotsXML,
	}
}
