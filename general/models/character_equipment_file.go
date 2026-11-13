package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CharacterEquipmentFile interface {
	smvgo.IModel
	ReferenceId() string
	RequiredStats() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type characterEquipmentFile struct {
	referenceId   string
	requiredStats string
	name          string
	imageURL      string
	uRL           string
}

func (cEF characterEquipmentFile) Id() string {
	return cEF.referenceId
}

func (cEF characterEquipmentFile) ReferenceId() string {
	return cEF.referenceId
}

func (cEF characterEquipmentFile) RequiredStats() string {
	return cEF.requiredStats
}

func (cEF characterEquipmentFile) Name() string {
	return cEF.name
}

func (cEF characterEquipmentFile) ImageURL() string {
	return cEF.imageURL
}

func (cEF characterEquipmentFile) URL() string {
	return cEF.uRL
}

func (cEF characterEquipmentFile) Clone() smvgo.IModel {
	return characterEquipmentFile{
		referenceId:   cEF.referenceId,
		requiredStats: cEF.requiredStats,
		name:          cEF.name,
		imageURL:      cEF.imageURL,
		uRL:           cEF.uRL,
	}
}

func (cEF characterEquipmentFile) ToMap() map[string]any {
	return map[string]any{
		"reference_id":   cEF.referenceId,
		"required_stats": cEF.requiredStats,
		"name":           cEF.name,
		"image_url":      cEF.imageURL,
		"url":            cEF.uRL,
	}
}

func (cEF characterEquipmentFile) final() {
}
