package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type JsonipRepository[T Jsonip, Y Jsonips[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type jsonipRepository struct {
}

func (jR *jsonipRepository) Dispose() {
}

func (jR *jsonipRepository) FromMap(m map[string]any) Jsonip {
	return jsonip{
		ip: smvgo.GetSafeValue[string](m, "ip", ""),
	}
}

func (jR *jsonipRepository) FromMaps(ms []map[string]any) Jsonips[Jsonip] {
	array := make([]Jsonip, 0, len(ms))
	for _, m := range ms {
		array = append(array, jR.FromMap(m))
	}
	return &jsonips{array: array}
}

func (jR *jsonipRepository) final() {
}

func NewJsonipRepository() JsonipRepository[Jsonip, Jsonips[Jsonip]] {
	return &jsonipRepository{}
}
