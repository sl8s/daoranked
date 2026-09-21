package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Examples[T Example] interface {
	smvgo.IModels[T]
	final()
}

type examples struct {
	array []Example
}

func (es *examples) Models() []Example {
	return es.array
}

func (es *examples) SetModels(array []Example) {
	es.array = array
}

func (es *examples) Clone() smvgo.IModels[Example] {
	array := es.array
	newArray := make([]Example, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Example))
	}
	return &examples{array: newArray}
}

func (es *examples) ToMaps() []map[string]any {
	array := es.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (es *examples) final() {
}

func NewExamples(array []Example) Examples[Example] {
	return &examples{
		array: array,
	}
}
