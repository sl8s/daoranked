package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type SpecializationFileRepository[T SpecializationFile, Y SpecializationsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type specializationFileRepository struct {
}

func (sFR *specializationFileRepository) Dispose() {
}

func (sFR *specializationFileRepository) FromMap(m map[string]any) SpecializationFile {
	return specializationFile{
		id:       smvgo.GetSafeValue[string](m, "id", ""),
		classId:  smvgo.GetSafeValue[string](m, "class_id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (sFR *specializationFileRepository) FromMaps(ms []map[string]any) SpecializationsFile[SpecializationFile] {
	array := make([]SpecializationFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, sFR.FromMap(m))
	}
	return &specializationsFile{array: array}
}

func (sFR *specializationFileRepository) final() {
}

func NewSpecializationFileRepository() SpecializationFileRepository[SpecializationFile, SpecializationsFile[SpecializationFile]] {
	return &specializationFileRepository{}
}
