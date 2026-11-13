package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CharacterEquipmentsFile[T CharacterEquipmentFile] interface {
	smvgo.IModels[T]
	final()
}

type characterEquipmentsFile struct {
	array []CharacterEquipmentFile
}

func (cEsF *characterEquipmentsFile) Models() []CharacterEquipmentFile {
	return cEsF.array
}

func (cEsF *characterEquipmentsFile) SetModels(array []CharacterEquipmentFile) {
	cEsF.array = array
}

func (cEsF *characterEquipmentsFile) Clone() smvgo.IModels[CharacterEquipmentFile] {
	array := cEsF.array
	newArray := make([]CharacterEquipmentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(CharacterEquipmentFile))
	}
	return &characterEquipmentsFile{array: newArray}
}

func (cEsF *characterEquipmentsFile) ToMaps() []map[string]any {
	array := cEsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (cEsF *characterEquipmentsFile) final() {
}
