package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type OriginsFile[T OriginFile] interface {
	smvgo.IModels[T]
	final()
}

type originsFile struct {
	array []OriginFile
}

func (osF *originsFile) Models() []OriginFile {
	return osF.array
}

func (osF *originsFile) SetModels(array []OriginFile) {
	osF.array = array
}

func (osF *originsFile) Clone() smvgo.IModels[OriginFile] {
	array := osF.array
	newArray := make([]OriginFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(OriginFile))
	}
	return &originsFile{array: newArray}
}

func (osF *originsFile) ToMaps() []map[string]any {
	array := osF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (osF *originsFile) final() {
}

func NewOriginsFile(array []OriginFile) OriginsFile[OriginFile] {
	return &originsFile{
		array: array,
	}
}
