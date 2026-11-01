package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ClassesFile[T ClassFile] interface {
	smvgo.IModels[T]
	final()
}

type classesFile struct {
	array []ClassFile
}

func (csF *classesFile) Models() []ClassFile {
	return csF.array
}

func (csF *classesFile) SetModels(array []ClassFile) {
	csF.array = array
}

func (csF *classesFile) Clone() smvgo.IModels[ClassFile] {
	array := csF.array
	newArray := make([]ClassFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(ClassFile))
	}
	return &classesFile{array: newArray}
}

func (csF *classesFile) ToMaps() []map[string]any {
	array := csF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (csF *classesFile) final() {
}

func NewClassesFile(array []ClassFile) ClassesFile[ClassFile] {
	return &classesFile{
		array: array,
	}
}
