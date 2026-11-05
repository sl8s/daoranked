package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type ExceptionalTalentFileRepository[T ExceptionalTalentFile, Y ExceptionalTalentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type exceptionalTalentFileRepository struct {
}

func (eTFR *exceptionalTalentFileRepository) Dispose() {
}

func (eTFR *exceptionalTalentFileRepository) FromMap(m map[string]any) ExceptionalTalentFile {
	return exceptionalTalentFile{
		id:       smvgo.GetSafeValue[string](m, "id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (eTFR *exceptionalTalentFileRepository) FromMaps(ms []map[string]any) ExceptionalTalentsFile[ExceptionalTalentFile] {
	array := make([]ExceptionalTalentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, eTFR.FromMap(m))
	}
	return &exceptionalTalentsFile{array: array}
}

func (eTFR *exceptionalTalentFileRepository) final() {
}

func NewExceptionalTalentFileRepository() ExceptionalTalentFileRepository[ExceptionalTalentFile, ExceptionalTalentsFile[ExceptionalTalentFile]] {
	return &exceptionalTalentFileRepository{}
}
