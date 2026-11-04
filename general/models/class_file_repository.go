package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type ClassFileRepository[T ClassFile, Y ClassesFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type classFileRepository struct {
}

func (cFR *classFileRepository) Dispose() {
}

func (cFR *classFileRepository) FromMap(m map[string]any) ClassFile {
	return classFile{
		classId:  smvgo.GetSafeValue[string](m, "class_id", ""),
		raceId:   smvgo.GetSafeValue[string](m, "race_id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (cFR *classFileRepository) FromMaps(ms []map[string]any) ClassesFile[ClassFile] {
	array := make([]ClassFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, cFR.FromMap(m))
	}
	return &classesFile{array: array}
}

func (cFR *classFileRepository) final() {
}

func NewClassFileRepository() ClassFileRepository[ClassFile, ClassesFile[ClassFile]] {
	return &classFileRepository{}
}
