package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Ids[T Id] interface {
	smvgo.IModels[T]
	final()
}

type ids struct {
	array []Id
}

func (is *ids) Models() []Id {
	return is.array
}

func (is *ids) SetModels(array []Id) {
	is.array = array
}

func (is *ids) Clone() smvgo.IModels[Id] {
	array := is.array
	newArray := make([]Id, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Id))
	}
	return &ids{array: newArray}
}

func (is *ids) ToMaps() []map[string]any {
	array := is.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (is *ids) final() {
}

func NewIds(array []Id) Ids[Id] {
	return &ids{
		array: array,
	}
}
