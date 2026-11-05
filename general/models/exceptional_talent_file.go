package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ExceptionalTalentFile interface {
	smvgo.IModel
	Name() string
	ImageURL() string
	URL() string
	final()
}

type exceptionalTalentFile struct {
	id       string
	name     string
	imageURL string
	uRL      string
}

func (eTF exceptionalTalentFile) Id() string {
	return eTF.id
}

func (eTF exceptionalTalentFile) Name() string {
	return eTF.name
}

func (eTF exceptionalTalentFile) ImageURL() string {
	return eTF.imageURL
}

func (eTF exceptionalTalentFile) URL() string {
	return eTF.uRL
}

func (eTF exceptionalTalentFile) Clone() smvgo.IModel {
	return exceptionalTalentFile{
		id:       eTF.id,
		name:     eTF.name,
		imageURL: eTF.imageURL,
		uRL:      eTF.uRL,
	}
}

func (eTF exceptionalTalentFile) ToMap() map[string]any {
	return map[string]any{
		"id":        eTF.id,
		"name":      eTF.name,
		"image_url": eTF.imageURL,
		"url":       eTF.uRL,
	}
}

func (eTF exceptionalTalentFile) final() {
}

func NewExceptionalTalentFile(id string, name string, imageURL string, uRL string) ExceptionalTalentFile {
	return exceptionalTalentFile{
		id:       id,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
