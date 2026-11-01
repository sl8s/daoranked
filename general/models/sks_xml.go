package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SksXML[T SkXML] interface {
	smvgo.IModels[T]
	final()
}

type sksXML struct {
	array []SkXML
}

func (ssXML *sksXML) Models() []SkXML {
	return ssXML.array
}

func (ssXML *sksXML) SetModels(array []SkXML) {
	ssXML.array = array
}

func (ssXML *sksXML) Clone() smvgo.IModels[SkXML] {
	array := ssXML.array
	newArray := make([]SkXML, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(SkXML))
	}
	return &sksXML{array: newArray}
}

func (ssXML *sksXML) ToMaps() []map[string]any {
	array := ssXML.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ssXML *sksXML) final() {
}

func NewSksXML(array []SkXML) SksXML[SkXML] {
	return &sksXML{
		array: array,
	}
}
