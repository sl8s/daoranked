package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ExampleRepository[T Example, Y Examples[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type exampleRepository struct {
}

func (eR *exampleRepository) Dispose() {
}

func (eR *exampleRepository) FromMap(m map[string]any) Example {
	return example{
		id: smvgo.GetSafeValue[string](m, "id", ""),
	}
}

func (eR *exampleRepository) FromMaps(ms []map[string]any) Examples[Example] {
	array := make([]Example, 0, len(ms))
	for _, m := range ms {
		array = append(array, eR.FromMap(m))
	}
	return &examples{array: array}
}

func (eR *exampleRepository) final() {
}

func NewExampleRepository() ExampleRepository[Example, Examples[Example]] {
	return &exampleRepository{}
}
