package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SlotXML interface {
	smvgo.IModel
	Index() string
	ResRef() string
	StackSize() string
	final()
}

type slotXML struct {
	index     string
	resRef    string
	stackSize string
}

func (sXML slotXML) Id() string {
	return sXML.index
}

func (sXML slotXML) Index() string {
	return sXML.index
}

func (sXML slotXML) ResRef() string {
	return sXML.resRef
}

func (sXML slotXML) StackSize() string {
	return sXML.stackSize
}

func (sXML slotXML) Clone() smvgo.IModel {
	return slotXML{
		index:     sXML.index,
		resRef:    sXML.resRef,
		stackSize: sXML.stackSize,
	}
}

func (sXML slotXML) ToMap() map[string]any {
	return map[string]any{
		"-Index":     sXML.index,
		"-ResRef":    sXML.resRef,
		"-StackSize": sXML.stackSize,
	}
}

func (sXML slotXML) final() {
}

func NewSlotXML(index string, resRef string, stackSize string) SlotXML {
	return slotXML{
		index:     index,
		resRef:    resRef,
		stackSize: stackSize,
	}
}
