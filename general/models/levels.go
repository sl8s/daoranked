package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Levels[T Level] interface {
	smvgo.IModels[T]
	final()
}

type levels struct {
	array []Level
}

func (ls *levels) Models() []Level {
	return ls.array
}

func (ls *levels) SetModels(array []Level) {
	ls.array = array
}

func (ls *levels) Clone() smvgo.IModels[Level] {
	array := ls.array
	newArray := make([]Level, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Level))
	}
	return &levels{array: newArray}
}

func (ls *levels) ToMaps() []map[string]any {
	array := ls.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ls *levels) final() {
}

func NewLevels(array []Level) Levels[Level] {
	return &levels{
		array: array,
	}
}
