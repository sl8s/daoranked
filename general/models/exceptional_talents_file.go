package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ExceptionalTalentsFile[T ExceptionalTalentFile] interface {
	smvgo.IModels[T]
	final()
}

type exceptionalTalentsFile struct {
	array []ExceptionalTalentFile
}

func (eTsF *exceptionalTalentsFile) Models() []ExceptionalTalentFile {
	return eTsF.array
}

func (eTsF *exceptionalTalentsFile) SetModels(array []ExceptionalTalentFile) {
	eTsF.array = array
}

func (eTsF *exceptionalTalentsFile) Clone() smvgo.IModels[ExceptionalTalentFile] {
	array := eTsF.array
	newArray := make([]ExceptionalTalentFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(ExceptionalTalentFile))
	}
	return &exceptionalTalentsFile{array: newArray}
}

func (eTsF *exceptionalTalentsFile) ToMaps() []map[string]any {
	array := eTsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (eTsF *exceptionalTalentsFile) final() {
}

func NewExceptionalTalentsFile(array []ExceptionalTalentFile) ExceptionalTalentsFile[ExceptionalTalentFile] {
	return &exceptionalTalentsFile{
		array: array,
	}
}
