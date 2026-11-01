package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type LimitRepository[T Limit, Y Limits[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type limitRepository struct {
}

func (lR *limitRepository) Dispose() {
}

func (lR *limitRepository) FromMap(m map[string]any) Limit {
	return limit{
		userId:                      smvgo.GetSafeValue[string](m, "user_id", ""),
		updatedAt:                   smvgo.GetSafeValue[time.Time](m, "updated_at", utilities.GetDefaultTime()),
		numberAttemptsUploadedFiles: smvgo.GetSafeValue[int](m, "number_attempts_uploaded_files", -1),
	}
}

func (lR *limitRepository) FromMaps(ms []map[string]any) Limits[Limit] {
	array := make([]Limit, 0, len(ms))
	for _, m := range ms {
		array = append(array, lR.FromMap(m))
	}
	return &limits{array: array}
}

func (lR *limitRepository) final() {
}

func NewLimitRepository() LimitRepository[Limit, Limits[Limit]] {
	return &limitRepository{}
}
