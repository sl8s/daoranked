package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EsXML[T EXML] interface {
	smvgo.IModels[T]
	final()
}

type esXML struct {
	array []EXML
}

func (esqXML *esXML) Models() []EXML {
	return esqXML.array
}

func (esqXML *esXML) SetModels(array []EXML) {
	esqXML.array = array
}

func (esqXML *esXML) Clone() smvgo.IModels[EXML] {
	array := esqXML.array
	newArray := make([]EXML, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(EXML))
	}
	return &esXML{array: newArray}
}

func (esqXML *esXML) ToMaps() []map[string]any {
	array := esqXML.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (esqXML *esXML) final() {
}

func NewEsXML(array []EXML) EsXML[EXML] {
	return &esXML{
		array: array,
	}
}
