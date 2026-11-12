package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CompanionCharactersFile[T CompanionCharacterFile] interface {
	smvgo.IModels[T]
	final()
}

type companionCharactersFile struct {
	array []CompanionCharacterFile
}

func (cCsF *companionCharactersFile) Models() []CompanionCharacterFile {
	return cCsF.array
}

func (cCsF *companionCharactersFile) SetModels(array []CompanionCharacterFile) {
	cCsF.array = array
}

func (cCsF *companionCharactersFile) Clone() smvgo.IModels[CompanionCharacterFile] {
	array := cCsF.array
	newArray := make([]CompanionCharacterFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(CompanionCharacterFile))
	}
	return &companionCharactersFile{array: newArray}
}

func (cCsF *companionCharactersFile) ToMaps() []map[string]any {
	array := cCsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (cCsF *companionCharactersFile) final() {
}
