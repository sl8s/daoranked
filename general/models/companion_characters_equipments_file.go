package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CompanionCharactersEquipmentsFile[T CompanionCharacterEquipmentFile] interface {
	smvgo.IModels[T]
	final()
}

type companionCharactersEquipmentsFile struct {
	array []CompanionCharacterEquipmentFile
}

func (cCsEsF *companionCharactersEquipmentsFile) Models() []CompanionCharacterEquipmentFile {
	return cCsEsF.array
}

func (cCsEsF *companionCharactersEquipmentsFile) SetModels(array []CompanionCharacterEquipmentFile) {
	cCsEsF.array = array
}

func (cCsEsF *companionCharactersEquipmentsFile) Clone() smvgo.IModels[CompanionCharacterEquipmentFile] {
	array := cCsEsF.array
	newArray := make([]CompanionCharacterEquipmentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(CompanionCharacterEquipmentFile))
	}
	return &companionCharactersEquipmentsFile{array: newArray}
}

func (cCsEsF *companionCharactersEquipmentsFile) ToMaps() []map[string]any {
	array := cCsEsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (cCsEsF *companionCharactersEquipmentsFile) final() {
}
