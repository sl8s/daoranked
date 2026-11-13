package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CompanionCharacterEquipmentFile interface {
	smvgo.IModel
	ReferenceId() string
	CompanionCharacterId() string
	RequiredStats() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type companionCharacterEquipmentFile struct {
	referenceId          string
	companionCharacterId string
	requiredStats        string
	name                 string
	imageURL             string
	uRL                  string
}

func (cCEF companionCharacterEquipmentFile) Id() string {
	return cCEF.referenceId
}

func (cCEF companionCharacterEquipmentFile) ReferenceId() string {
	return cCEF.referenceId
}

func (cCEF companionCharacterEquipmentFile) CompanionCharacterId() string {
	return cCEF.companionCharacterId
}

func (cCEF companionCharacterEquipmentFile) RequiredStats() string {
	return cCEF.requiredStats
}

func (cCEF companionCharacterEquipmentFile) Name() string {
	return cCEF.name
}

func (cCEF companionCharacterEquipmentFile) ImageURL() string {
	return cCEF.imageURL
}

func (cCEF companionCharacterEquipmentFile) URL() string {
	return cCEF.uRL
}

func (cCEF companionCharacterEquipmentFile) Clone() smvgo.IModel {
	return companionCharacterEquipmentFile{
		referenceId:          cCEF.referenceId,
		companionCharacterId: cCEF.companionCharacterId,
		requiredStats:        cCEF.requiredStats,
		name:                 cCEF.name,
		imageURL:             cCEF.imageURL,
		uRL:                  cCEF.uRL,
	}
}

func (cCEF companionCharacterEquipmentFile) ToMap() map[string]any {
	return map[string]any{
		"reference_id":           cCEF.referenceId,
		"companion_character_id": cCEF.companionCharacterId,
		"required_stats":         cCEF.requiredStats,
		"name":                   cCEF.name,
		"image_url":              cCEF.imageURL,
		"url":                    cCEF.uRL,
	}
}

func (cCEF companionCharacterEquipmentFile) final() {
}
