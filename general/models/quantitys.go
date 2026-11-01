package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Quantitys[T Quantity] interface {
	smvgo.IModels[T]
	final()
}

type quantitys struct {
	array []Quantity
}

func (qs *quantitys) Models() []Quantity {
	return qs.array
}

func (qs *quantitys) SetModels(array []Quantity) {
	qs.array = array
}

func (qs *quantitys) Clone() smvgo.IModels[Quantity] {
	array := qs.array
	newArray := make([]Quantity, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Quantity))
	}
	return &quantitys{array: newArray}
}

func (qs *quantitys) ToMaps() []map[string]any {
	array := qs.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (qs *quantitys) final() {
}

func NewQuantitys(array []Quantity) Quantitys[Quantity] {
	return &quantitys{
		array: array,
	}
}
