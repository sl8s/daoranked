package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type OriginFileRepository[T OriginFile, Y OriginsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type originFileRepository struct {
}

func (oFR *originFileRepository) Dispose() {
}

func (oFR *originFileRepository) FromMap(m map[string]any) OriginFile {
	return originFile{
		originId: smvgo.GetSafeValue[string](m, "origin_id", ""),
		raceId:   smvgo.GetSafeValue[string](m, "race_id", ""),
		classId:  smvgo.GetSafeValue[string](m, "class_id", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (oFR *originFileRepository) FromMaps(ms []map[string]any) OriginsFile[OriginFile] {
	array := make([]OriginFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, oFR.FromMap(m))
	}
	return &originsFile{array: array}
}

func (oFR *originFileRepository) final() {
}

func NewOriginFileRepository() OriginFileRepository[OriginFile, OriginsFile[OriginFile]] {
	return &originFileRepository{}
}
