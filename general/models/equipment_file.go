package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EquipmentFile interface {
	smvgo.IModel
	ReferenceId() string
	RequiredStats() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type equipmentFile struct {
	referenceId   string
	requiredStats string
	name          string
	imageURL      string
	uRL           string
}

func (eF equipmentFile) Id() string {
	return eF.referenceId
}

func (eF equipmentFile) ReferenceId() string {
	return eF.referenceId
}

func (eF equipmentFile) RequiredStats() string {
	return eF.requiredStats
}

func (eF equipmentFile) Name() string {
	return eF.name
}

func (eF equipmentFile) ImageURL() string {
	return eF.imageURL
}

func (eF equipmentFile) URL() string {
	return eF.uRL
}

func (eF equipmentFile) Clone() smvgo.IModel {
	return equipmentFile{
		referenceId:   eF.referenceId,
		requiredStats: eF.requiredStats,
		name:          eF.name,
		imageURL:      eF.imageURL,
		uRL:           eF.uRL,
	}
}

func (eF equipmentFile) ToMap() map[string]any {
	return map[string]any{
		"reference_id":   eF.referenceId,
		"required_stats": eF.requiredStats,
		"name":           eF.name,
		"image_url":      eF.imageURL,
		"url":            eF.uRL,
	}
}

func (eF equipmentFile) final() {
}

func NewEquipmentFile(referenceId string, requiredStats string, name string, imageURL string, uRL string) EquipmentFile {
	return equipmentFile{
		referenceId:   referenceId,
		requiredStats: requiredStats,
		name:          name,
		imageURL:      imageURL,
		uRL:           uRL,
	}
}
