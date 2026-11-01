package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SpecializationsFile[T SpecializationFile] interface {
	smvgo.IModels[T]
	final()
}

type specializationsFile struct {
	array []SpecializationFile
}

func (ssF *specializationsFile) Models() []SpecializationFile {
	return ssF.array
}

func (ssF *specializationsFile) SetModels(array []SpecializationFile) {
	ssF.array = array
}

func (ssF *specializationsFile) Clone() smvgo.IModels[SpecializationFile] {
	array := ssF.array
	newArray := make([]SpecializationFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(SpecializationFile))
	}
	return &specializationsFile{array: newArray}
}

func (ssF *specializationsFile) ToMaps() []map[string]any {
	array := ssF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ssF *specializationsFile) final() {
}

func NewSpecializationsFile(array []SpecializationFile) SpecializationsFile[SpecializationFile] {
	return &specializationsFile{
		array: array,
	}
}
