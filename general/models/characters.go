package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Characters[T Character] interface {
	smvgo.IModels[T]
	final()
}

type characters struct {
	array []Character
}

func (cs *characters) Models() []Character {
	return cs.array
}

func (cs *characters) SetModels(array []Character) {
	cs.array = array
}

func (cs *characters) Clone() smvgo.IModels[Character] {
	array := cs.array
	newArray := make([]Character, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Character))
	}
	return &characters{array: newArray}
}

func (cs *characters) ToMaps() []map[string]any {
	array := cs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (cs *characters) final() {
}

func NewCharacters(array []Character) Characters[Character] {
	return &characters{
		array: array,
	}
}
