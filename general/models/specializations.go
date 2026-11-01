package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Specializations[T Specialization] interface {
	smvgo.IModels[T]
	final()
}

type specializations struct {
	array []Specialization
}

func (ss *specializations) Models() []Specialization {
	return ss.array
}

func (ss *specializations) SetModels(array []Specialization) {
	ss.array = array
}

func (ss *specializations) Clone() smvgo.IModels[Specialization] {
	array := ss.array
	newArray := make([]Specialization, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Specialization))
	}
	return &specializations{array: newArray}
}

func (ss *specializations) ToMaps() []map[string]any {
	array := ss.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ss *specializations) final() {
}

func NewSpecializations(array []Specialization) Specializations[Specialization] {
	return &specializations{
		array: array,
	}
}
