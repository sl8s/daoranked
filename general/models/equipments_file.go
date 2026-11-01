package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EquipmentsFile[T EquipmentFile] interface {
	smvgo.IModels[T]
	final()
}

type equipmentsFile struct {
	array []EquipmentFile
}

func (esF *equipmentsFile) Models() []EquipmentFile {
	return esF.array
}

func (esF *equipmentsFile) SetModels(array []EquipmentFile) {
	esF.array = array
}

func (esF *equipmentsFile) Clone() smvgo.IModels[EquipmentFile] {
	array := esF.array
	newArray := make([]EquipmentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(EquipmentFile))
	}
	return &equipmentsFile{array: newArray}
}

func (esF *equipmentsFile) ToMaps() []map[string]any {
	array := esF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (esF *equipmentsFile) final() {
}

func NewEquipmentsFile(array []EquipmentFile) EquipmentsFile[EquipmentFile] {
	return &equipmentsFile{
		array: array,
	}
}
