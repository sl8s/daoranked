package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalsXML[T TalXML] interface {
	smvgo.IModels[T]
	final()
}

type talsXML struct {
	array []TalXML
}

func (tsXML *talsXML) Models() []TalXML {
	return tsXML.array
}

func (tsXML *talsXML) SetModels(array []TalXML) {
	tsXML.array = array
}

func (tsXML *talsXML) Clone() smvgo.IModels[TalXML] {
	array := tsXML.array
	newArray := make([]TalXML, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(TalXML))
	}
	return &talsXML{array: newArray}
}

func (tsXML *talsXML) ToMaps() []map[string]any {
	array := tsXML.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (tsXML *talsXML) final() {
}

func NewTalsXML(array []TalXML) TalsXML[TalXML] {
	return &talsXML{
		array: array,
	}
}
