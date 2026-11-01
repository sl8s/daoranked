package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Limits[T Limit] interface {
	smvgo.IModels[T]
	final()
}

type limits struct {
	array []Limit
}

func (ls *limits) Models() []Limit {
	return ls.array
}

func (ls *limits) SetModels(array []Limit) {
	ls.array = array
}

func (ls *limits) Clone() smvgo.IModels[Limit] {
	array := ls.array
	newArray := make([]Limit, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Limit))
	}
	return &limits{array: newArray}
}

func (ls *limits) ToMaps() []map[string]any {
	array := ls.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ls *limits) final() {
}

func NewLimits(array []Limit) Limits[Limit] {
	return &limits{
		array: array,
	}
}
