package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SlotXML interface {
	smvgo.IModel
	Index() int
	ResRef() string
	StackSize() int
	final()
}

type slotXML struct {
	index     int
	resRef    string
	stackSize int
}

func (sXML slotXML) Id() string {
	return fmt.Sprintf("%d", sXML.index)
}

func (sXML slotXML) Index() int {
	return sXML.index
}

func (sXML slotXML) ResRef() string {
	return sXML.resRef
}

func (sXML slotXML) StackSize() int {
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

func NewSlotXML(index int, resRef string, stackSize int) SlotXML {
	return slotXML{
		index:     index,
		resRef:    resRef,
		stackSize: stackSize,
	}
}
