package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Talents[T Talent] interface {
	smvgo.IModels[T]
	final()
}

type talents struct {
	array []Talent
}

func (ts *talents) Models() []Talent {
	return ts.array
}

func (ts *talents) SetModels(array []Talent) {
	ts.array = array
}

func (ts *talents) Clone() smvgo.IModels[Talent] {
	array := ts.array
	newArray := make([]Talent, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Talent))
	}
	return &talents{array: newArray}
}

func (ts *talents) ToMaps() []map[string]any {
	array := ts.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ts *talents) final() {
}

func NewTalents(array []Talent) Talents[Talent] {
	return &talents{
		array: array,
	}
}
