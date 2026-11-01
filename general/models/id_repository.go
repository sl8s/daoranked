package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type IdRepository[T Id, Y Ids[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type idRepository struct {
}

func (iR *idRepository) Dispose() {
}

func (iR *idRepository) FromMap(m map[string]any) Id {
	return id{
		str: smvgo.GetSafeValue[string](m, "id", ""),
	}
}

func (iR *idRepository) FromMaps(ms []map[string]any) Ids[Id] {
	array := make([]Id, 0, len(ms))
	for _, m := range ms {
		array = append(array, iR.FromMap(m))
	}
	return &ids{array: array}
}

func (iR *idRepository) final() {
}

func NewIdRepository() IdRepository[Id, Ids[Id]] {
	return &idRepository{}
}
