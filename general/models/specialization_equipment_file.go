package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SpecializationEquipmentFile interface {
	smvgo.IModel
	ReferenceId() string
	SpecializationId() string
	RequiredStats() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type specializationEquipmentFile struct {
	referenceId      string
	specializationId string
	requiredStats    string
	name             string
	imageURL         string
	uRL              string
}

func (sEF specializationEquipmentFile) Id() string {
	return sEF.referenceId
}

func (sEF specializationEquipmentFile) ReferenceId() string {
	return sEF.referenceId
}

func (sEF specializationEquipmentFile) SpecializationId() string {
	return sEF.specializationId
}

func (sEF specializationEquipmentFile) RequiredStats() string {
	return sEF.requiredStats
}

func (sEF specializationEquipmentFile) Name() string {
	return sEF.name
}

func (sEF specializationEquipmentFile) ImageURL() string {
	return sEF.imageURL
}

func (sEF specializationEquipmentFile) URL() string {
	return sEF.uRL
}

func (sEF specializationEquipmentFile) Clone() smvgo.IModel {
	return specializationEquipmentFile{
		referenceId:      sEF.referenceId,
		specializationId: sEF.specializationId,
		requiredStats:    sEF.requiredStats,
		name:             sEF.name,
		imageURL:         sEF.imageURL,
		uRL:              sEF.uRL,
	}
}

func (sEF specializationEquipmentFile) ToMap() map[string]any {
	return map[string]any{
		"reference_id":      sEF.referenceId,
		"specialization_id": sEF.specializationId,
		"required_stats":    sEF.requiredStats,
		"name":              sEF.name,
		"image_url":         sEF.imageURL,
		"url":               sEF.uRL,
	}
}

func (sEF specializationEquipmentFile) final() {
}
