package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SlotsXML[T SlotXML] interface {
	smvgo.IModels[T]
	final()
}

type slotsXML struct {
	array []SlotXML
}

func (ssXML *slotsXML) Models() []SlotXML {
	return ssXML.array
}

func (ssXML *slotsXML) SetModels(array []SlotXML) {
	ssXML.array = array
}

func (ssXML *slotsXML) Clone() smvgo.IModels[SlotXML] {
	array := ssXML.array
	newArray := make([]SlotXML, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(SlotXML))
	}
	return &slotsXML{array: newArray}
}

func (ssXML *slotsXML) ToMaps() []map[string]any {
	array := ssXML.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ssXML *slotsXML) final() {
}

func NewSlotsXML(array []SlotXML) SlotsXML[SlotXML] {
	return &slotsXML{
		array: array,
	}
}
