package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type SpecializationEquipmentFileRepository[T SpecializationEquipmentFile, Y SpecializationsEquipmentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type specializationEquipmentFileRepository struct {
}

func (sEFR *specializationEquipmentFileRepository) Dispose() {
}

func (sEFR *specializationEquipmentFileRepository) FromMap(m map[string]any) SpecializationEquipmentFile {
	return specializationEquipmentFile{
		referenceId:      smvgo.GetSafeValue[string](m, "reference_id", ""),
		specializationId: smvgo.GetSafeValue[string](m, "specialization_id", ""),
		requiredStats:    smvgo.GetSafeValue[string](m, "required_stats", ""),
		name:             smvgo.GetSafeValue[string](m, "name", ""),
		imageURL:         smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:              smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (sEFR *specializationEquipmentFileRepository) FromMaps(ms []map[string]any) SpecializationsEquipmentsFile[SpecializationEquipmentFile] {
	array := make([]SpecializationEquipmentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, sEFR.FromMap(m))
	}
	return &specializationsEquipmentsFile{array: array}
}

func (sEFR *specializationEquipmentFileRepository) final() {
}

func NewSpecializationEquipmentFileRepository() SpecializationEquipmentFileRepository[SpecializationEquipmentFile, SpecializationsEquipmentsFile[SpecializationEquipmentFile]] {
	return &specializationEquipmentFileRepository{}
}
