package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type GenderXRaceFileRepository[T GenderXRaceFile, Y GendersXRacesFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type genderXRaceFileRepository struct {
}

func (gXRFR *genderXRaceFileRepository) Dispose() {
}

func (gXRFR *genderXRaceFileRepository) FromMap(m map[string]any) GenderXRaceFile {
	return genderXRaceFile{
		id:       smvgo.GetSafeValue[string](m, "id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (gXRFR *genderXRaceFileRepository) FromMaps(ms []map[string]any) GendersXRacesFile[GenderXRaceFile] {
	array := make([]GenderXRaceFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, gXRFR.FromMap(m))
	}
	return &gendersXRacesFile{array: array}
}

func (gXRFR *genderXRaceFileRepository) final() {
}

func NewGenderXRaceFileRepository() GenderXRaceFileRepository[GenderXRaceFile, GendersXRacesFile[GenderXRaceFile]] {
	return &genderXRaceFileRepository{}
}
