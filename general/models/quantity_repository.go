package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database
type QuantityRepository[T Quantity, Y Quantitys[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type quantityRepository struct {
}

func (qR *quantityRepository) Dispose() {
}

func (qR *quantityRepository) FromMap(m map[string]any) Quantity {
	return quantity{
		number: smvgo.GetSafeValue[int](m, "number", -1),
	}
}

func (qR *quantityRepository) FromMaps(ms []map[string]any) Quantitys[Quantity] {
	array := make([]Quantity, 0, len(ms))
	for _, m := range ms {
		array = append(array, qR.FromMap(m))
	}
	return &quantitys{array: array}
}

func (qR *quantityRepository) final() {
}

func NewQuantityRepository() QuantityRepository[Quantity, Quantitys[Quantity]] {
	return &quantityRepository{}
}
