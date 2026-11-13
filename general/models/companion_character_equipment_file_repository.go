package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type CompanionCharacterEquipmentFileRepository[T CompanionCharacterEquipmentFile, Y CompanionCharactersEquipmentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type companionCharacterEquipmentFileRepository struct {
}

func (cCEFR *companionCharacterEquipmentFileRepository) Dispose() {
}

func (cCEFR *companionCharacterEquipmentFileRepository) FromMap(m map[string]any) CompanionCharacterEquipmentFile {
	return companionCharacterEquipmentFile{
		referenceId:          smvgo.GetSafeValue[string](m, "reference_id", ""),
		companionCharacterId: smvgo.GetSafeValue[string](m, "companion_character_id", ""),
		requiredStats:        smvgo.GetSafeValue[string](m, "required_stats", ""),
		name:                 smvgo.GetSafeValue[string](m, "name", ""),
		imageURL:             smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:                  smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (cCEFR *companionCharacterEquipmentFileRepository) FromMaps(ms []map[string]any) CompanionCharactersEquipmentsFile[CompanionCharacterEquipmentFile] {
	array := make([]CompanionCharacterEquipmentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, cCEFR.FromMap(m))
	}
	return &companionCharactersEquipmentsFile{array: array}
}

func (cCEFR *companionCharacterEquipmentFileRepository) final() {
}

func NewCompanionCharacterEquipmentFileRepository() CompanionCharacterEquipmentFileRepository[CompanionCharacterEquipmentFile, CompanionCharactersEquipmentsFile[CompanionCharacterEquipmentFile]] {
	return &companionCharacterEquipmentFileRepository{}
}
