package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Jsonips[T Jsonip] interface {
	smvgo.IModels[T]
	final()
}

type jsonips struct {
	array []Jsonip
}

func (js *jsonips) Models() []Jsonip {
	return js.array
}

func (js *jsonips) SetModels(array []Jsonip) {
	js.array = array
}

func (js *jsonips) Clone() smvgo.IModels[Jsonip] {
	array := js.array
	newArray := make([]Jsonip, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Jsonip))
	}
	return &jsonips{array: newArray}
}

func (js *jsonips) ToMaps() []map[string]any {
	array := js.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (js *jsonips) final() {
}

func NewJsonips(array []Jsonip) Jsonips[Jsonip] {
	return &jsonips{
		array: array,
	}
}
