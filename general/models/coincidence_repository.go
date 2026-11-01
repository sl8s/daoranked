package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type CoincidenceRepository[T Coincidence, Y Coincidences[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type coincidenceRepository struct {
}

func (cR *coincidenceRepository) Dispose() {
}

func (cR *coincidenceRepository) FromMap(m map[string]any) Coincidence {
	return coincidence{
		hasMatched: smvgo.GetSafeValue[bool](m, "has_matched", false),
	}
}

func (cR *coincidenceRepository) FromMaps(ms []map[string]any) Coincidences[Coincidence] {
	array := make([]Coincidence, 0, len(ms))
	for _, m := range ms {
		array = append(array, cR.FromMap(m))
	}
	return &coincidences{array: array}
}

func (cR *coincidenceRepository) final() {
}

func NewCoincidenceRepository() CoincidenceRepository[Coincidence, Coincidences[Coincidence]] {
	return &coincidenceRepository{}
}
