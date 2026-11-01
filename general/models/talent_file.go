package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalentFile interface {
	smvgo.IModel
	Name() string
	ImageURL() string
	URL() string
	final()
}

type talentFile struct {
	id       string
	name     string
	imageURL string
	uRL      string
}

func (tF talentFile) Id() string {
	return tF.id
}

func (tF talentFile) Name() string {
	return tF.name
}

func (tF talentFile) ImageURL() string {
	return tF.imageURL
}

func (tF talentFile) URL() string {
	return tF.uRL
}

func (tF talentFile) Clone() smvgo.IModel {
	return talentFile{
		id:       tF.id,
		name:     tF.name,
		imageURL: tF.imageURL,
		uRL:      tF.uRL,
	}
}

func (tF talentFile) ToMap() map[string]any {
	return map[string]any{
		"id":        tF.id,
		"name":      tF.name,
		"image_url": tF.imageURL,
		"url":       tF.uRL,
	}
}

func (tF talentFile) final() {
}

func NewTalentFile(id string, name string, imageURL string, uRL string) TalentFile {
	return talentFile{
		id:       id,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
