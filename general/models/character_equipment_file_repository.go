package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type CharacterEquipmentFileRepository[T CharacterEquipmentFile, Y CharacterEquipmentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type characterEquipmentFileRepository struct {
}

func (cEFR *characterEquipmentFileRepository) Dispose() {
}

func (cEFR *characterEquipmentFileRepository) FromMap(m map[string]any) CharacterEquipmentFile {
	return characterEquipmentFile{
		referenceId:   smvgo.GetSafeValue[string](m, "reference_id", ""),
		requiredStats: smvgo.GetSafeValue[string](m, "required_stats", ""),
		name:          smvgo.GetSafeValue[string](m, "name", ""),
		imageURL:      smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:           smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (cEFR *characterEquipmentFileRepository) FromMaps(ms []map[string]any) CharacterEquipmentsFile[CharacterEquipmentFile] {
	array := make([]CharacterEquipmentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, cEFR.FromMap(m))
	}
	return &characterEquipmentsFile{array: array}
}

func (cEFR *characterEquipmentFileRepository) final() {
}

func NewCharacterEquipmentFileRepository() CharacterEquipmentFileRepository[CharacterEquipmentFile, CharacterEquipmentsFile[CharacterEquipmentFile]] {
	return &characterEquipmentFileRepository{}
}
