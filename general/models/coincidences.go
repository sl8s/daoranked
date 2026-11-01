package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Coincidences[T Coincidence] interface {
	smvgo.IModels[T]
	final()
}

type coincidences struct {
	array []Coincidence
}

func (cs *coincidences) Models() []Coincidence {
	return cs.array
}

func (cs *coincidences) SetModels(array []Coincidence) {
	cs.array = array
}

func (cs *coincidences) Clone() smvgo.IModels[Coincidence] {
	array := cs.array
	newArray := make([]Coincidence, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Coincidence))
	}
	return &coincidences{array: newArray}
}

func (cs *coincidences) ToMaps() []map[string]any {
	array := cs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (cs *coincidences) final() {
}

func NewCoincidences(array []Coincidence) Coincidences[Coincidence] {
	return &coincidences{
		array: array,
	}
}
