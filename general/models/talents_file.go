package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalentsFile[T TalentFile] interface {
	smvgo.IModels[T]
	final()
}

type talentsFile struct {
	array []TalentFile
}

func (tsF *talentsFile) Models() []TalentFile {
	return tsF.array
}

func (tsF *talentsFile) SetModels(array []TalentFile) {
	tsF.array = array
}

func (tsF *talentsFile) Clone() smvgo.IModels[TalentFile] {
	array := tsF.array
	newArray := make([]TalentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(TalentFile))
	}
	return &talentsFile{array: newArray}
}

func (tsF *talentsFile) ToMaps() []map[string]any {
	array := tsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (tsF *talentsFile) final() {
}

func NewTalentsFile(array []TalentFile) TalentsFile[TalentFile] {
	return &talentsFile{
		array: array,
	}
}
