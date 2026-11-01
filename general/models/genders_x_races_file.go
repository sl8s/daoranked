package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GendersXRacesFile[T GenderXRaceFile] interface {
	smvgo.IModels[T]
	final()
}

type gendersXRacesFile struct {
	array []GenderXRaceFile
}

func (gsXRsF *gendersXRacesFile) Models() []GenderXRaceFile {
	return gsXRsF.array
}

func (gsXRsF *gendersXRacesFile) SetModels(array []GenderXRaceFile) {
	gsXRsF.array = array
}

func (gsXRsF *gendersXRacesFile) Clone() smvgo.IModels[GenderXRaceFile] {
	array := gsXRsF.array
	newArray := make([]GenderXRaceFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(GenderXRaceFile))
	}
	return &gendersXRacesFile{array: newArray}
}

func (gsXRsF *gendersXRacesFile) ToMaps() []map[string]any {
	array := gsXRsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (gsXRsF *gendersXRacesFile) final() {
}

func NewGendersXRacesFile(array []GenderXRaceFile) GendersXRacesFile[GenderXRaceFile] {
	return &gendersXRacesFile{
		array: array,
	}
}
