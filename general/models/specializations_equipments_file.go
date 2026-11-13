package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SpecializationsEquipmentsFile[T SpecializationEquipmentFile] interface {
	smvgo.IModels[T]
	final()
}

type specializationsEquipmentsFile struct {
	array []SpecializationEquipmentFile
}

func (ssEsF *specializationsEquipmentsFile) Models() []SpecializationEquipmentFile {
	return ssEsF.array
}

func (ssEsF *specializationsEquipmentsFile) SetModels(array []SpecializationEquipmentFile) {
	ssEsF.array = array
}

func (ssEsF *specializationsEquipmentsFile) Clone() smvgo.IModels[SpecializationEquipmentFile] {
	array := ssEsF.array
	newArray := make([]SpecializationEquipmentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(SpecializationEquipmentFile))
	}
	return &specializationsEquipmentsFile{array: newArray}
}

func (ssEsF *specializationsEquipmentsFile) ToMaps() []map[string]any {
	array := ssEsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ssEsF *specializationsEquipmentsFile) final() {
}
