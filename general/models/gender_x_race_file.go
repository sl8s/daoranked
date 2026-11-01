package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type GenderXRaceFile interface {
	smvgo.IModel
	Name() string
	ImageURL() string
	URL() string
	final()
}

type genderXRaceFile struct {
	id       string
	name     string
	imageURL string
	uRL      string
}

func (gXRF genderXRaceFile) Id() string {
	return gXRF.id
}

func (gXRF genderXRaceFile) Name() string {
	return gXRF.name
}

func (gXRF genderXRaceFile) ImageURL() string {
	return gXRF.imageURL
}

func (gXRF genderXRaceFile) URL() string {
	return gXRF.uRL
}

func (gXRF genderXRaceFile) Clone() smvgo.IModel {
	return genderXRaceFile{
		id:       gXRF.id,
		name:     gXRF.name,
		imageURL: gXRF.imageURL,
		uRL:      gXRF.uRL,
	}
}

func (gXRF genderXRaceFile) ToMap() map[string]any {
	return map[string]any{
		"id":        gXRF.id,
		"name":      gXRF.name,
		"image_url": gXRF.imageURL,
		"url":       gXRF.uRL,
	}
}

func (gXRF genderXRaceFile) final() {
}

func NewGenderXRaceFile(id string, name string, imageURL string, uRL string) GenderXRaceFile {
	return genderXRaceFile{
		id:       id,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
