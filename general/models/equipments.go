package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Equipments[T Equipment] interface {
	smvgo.IModels[T]
	final()
}

type equipments struct {
	array []Equipment
}

func (es *equipments) Models() []Equipment {
	return es.array
}

func (es *equipments) SetModels(array []Equipment) {
	es.array = array
}

func (es *equipments) Clone() smvgo.IModels[Equipment] {
	array := es.array
	newArray := make([]Equipment, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Equipment))
	}
	return &equipments{array: newArray}
}

func (es *equipments) ToMaps() []map[string]any {
	array := es.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (es *equipments) final() {
}

func NewEquipments(array []Equipment) Equipments[Equipment] {
	return &equipments{
		array: array,
	}
}
