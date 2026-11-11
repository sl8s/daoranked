package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type EquipmentFileRepository[T EquipmentFile, Y EquipmentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type equipmentFileRepository struct {
}

func (eFR *equipmentFileRepository) Dispose() {
}

func (eFR *equipmentFileRepository) FromMap(m map[string]any) EquipmentFile {
	return equipmentFile{
		referenceId:   smvgo.GetSafeValue[string](m, "reference_id", ""),
		requiredStats: smvgo.GetSafeValue[string](m, "required_stats", ""),
		name:          smvgo.GetSafeValue[string](m, "name", ""),
		imageURL:      smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:           smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (eFR *equipmentFileRepository) FromMaps(ms []map[string]any) EquipmentsFile[EquipmentFile] {
	array := make([]EquipmentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, eFR.FromMap(m))
	}
	return &equipmentsFile{array: array}
}

func (eFR *equipmentFileRepository) final() {
}

func NewEquipmentFileRepository() EquipmentFileRepository[EquipmentFile, EquipmentsFile[EquipmentFile]] {
	return &equipmentFileRepository{}
}
