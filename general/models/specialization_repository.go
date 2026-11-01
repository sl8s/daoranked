package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SpecializationRepository[T Specialization, Y Specializations[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type specializationRepository struct {
}

func (sR *specializationRepository) Dispose() {
}

func (sR *specializationRepository) FromMap(m map[string]any) Specialization {
	return specialization{
		id:          smvgo.GetSafeValue[string](m, "id", ""),
		characterId: smvgo.GetSafeValue[string](m, "character_id", ""),
		referenceId: smvgo.GetSafeValue[string](m, "reference_id", ""),
	}
}

func (sR *specializationRepository) FromMaps(ms []map[string]any) Specializations[Specialization] {
	array := make([]Specialization, 0, len(ms))
	for _, m := range ms {
		array = append(array, sR.FromMap(m))
	}
	return &specializations{array: array}
}

func (sR *specializationRepository) final() {
}

func NewSpecializationRepository() SpecializationRepository[Specialization, Specializations[Specialization]] {
	return &specializationRepository{}
}
