package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CompanionCharacterFileRepository[T CompanionCharacterFile, Y CompanionCharactersFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type companionCharacterFileRepository struct {
}

func (cCFR *companionCharacterFileRepository) Dispose() {
}

func (cCFR *companionCharacterFileRepository) FromMap(m map[string]any) CompanionCharacterFile {
	return companionCharacterFile{
		id:       smvgo.GetSafeValue[string](m, "id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		genderId: smvgo.GetSafeValue[string](m, "gender_id", ""),
		raceId:   smvgo.GetSafeValue[string](m, "race_id", ""),
		classId:  smvgo.GetSafeValue[string](m, "class_id", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (cCFR *companionCharacterFileRepository) FromMaps(ms []map[string]any) CompanionCharactersFile[CompanionCharacterFile] {
	array := make([]CompanionCharacterFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, cCFR.FromMap(m))
	}
	return &companionCharactersFile{array: array}
}

func (cCFR *companionCharacterFileRepository) final() {
}

func NewCompanionCharacterFileRepository() CompanionCharacterFileRepository[CompanionCharacterFile, CompanionCharactersFile[CompanionCharacterFile]] {
	return &companionCharacterFileRepository{}
}
