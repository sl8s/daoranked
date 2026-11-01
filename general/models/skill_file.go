package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkillFile interface {
	smvgo.IModel
	Name() string
	ImageURL() string
	URL() string
	final()
}

type skillFile struct {
	id       string
	name     string
	imageURL string
	uRL      string
}

func (sF skillFile) Id() string {
	return sF.id
}

func (sF skillFile) Name() string {
	return sF.name
}

func (sF skillFile) ImageURL() string {
	return sF.imageURL
}

func (sF skillFile) URL() string {
	return sF.uRL
}

func (sF skillFile) Clone() smvgo.IModel {
	return skillFile{
		id:       sF.id,
		name:     sF.name,
		imageURL: sF.imageURL,
		uRL:      sF.uRL,
	}
}

func (sF skillFile) ToMap() map[string]any {
	return map[string]any{
		"id":        sF.id,
		"name":      sF.name,
		"image_url": sF.imageURL,
		"url":       sF.uRL,
	}
}

func (sF skillFile) final() {
}

func NewSkillFile(id string, name string, imageURL string, uRL string) SkillFile {
	return skillFile{
		id:       id,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
