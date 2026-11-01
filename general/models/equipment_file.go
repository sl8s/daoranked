package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type EquipmentFile interface {
	smvgo.IModel
	Name() string
	ImageURL() string
	URL() string
	final()
}

type equipmentFile struct {
	id       string
	name     string
	imageURL string
	uRL      string
}

func (eF equipmentFile) Id() string {
	return eF.id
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
		id:       eF.id,
		name:     eF.name,
		imageURL: eF.imageURL,
		uRL:      eF.uRL,
	}
}

func (eF equipmentFile) ToMap() map[string]any {
	return map[string]any{
		"id":        eF.id,
		"name":      eF.name,
		"image_url": eF.imageURL,
		"url":       eF.uRL,
	}
}

func (eF equipmentFile) final() {
}

func NewEquipmentFile(id string, name string, imageURL string, uRL string) EquipmentFile {
	return equipmentFile{
		id:       id,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
