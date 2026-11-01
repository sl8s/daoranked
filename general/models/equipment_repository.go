package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EquipmentRepository[T Equipment, Y Equipments[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type equipmentRepository struct {
}

func (eR *equipmentRepository) Dispose() {
}

func (eR *equipmentRepository) FromMap(m map[string]any) Equipment {
	return equipment{
		id:          smvgo.GetSafeValue[string](m, "id", ""),
		levelId:     smvgo.GetSafeValue[string](m, "level_id", ""),
		referenceId: smvgo.GetSafeValue[string](m, "reference_id", ""),
		index:       smvgo.GetSafeValue[int](m, "index", -1),
	}
}

func (eR *equipmentRepository) FromMaps(ms []map[string]any) Equipments[Equipment] {
	array := make([]Equipment, 0, len(ms))
	for _, m := range ms {
		array = append(array, eR.FromMap(m))
	}
	return &equipments{array: array}
}

func (eR *equipmentRepository) final() {
}

func NewEquipmentRepository() EquipmentRepository[Equipment, Equipments[Equipment]] {
	return &equipmentRepository{}
}
