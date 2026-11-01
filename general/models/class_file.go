package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ClassFile interface {
	smvgo.IModel
	RaceId() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type classFile struct {
	id       string
	raceId   string
	name     string
	imageURL string
	uRL      string
}

func (cF classFile) Id() string {
	return cF.id
}

func (cF classFile) RaceId() string {
	return cF.raceId
}

func (cF classFile) Name() string {
	return cF.name
}

func (cF classFile) ImageURL() string {
	return cF.imageURL
}

func (cF classFile) URL() string {
	return cF.uRL
}

func (cF classFile) Clone() smvgo.IModel {
	return classFile{
		id:       cF.id,
		raceId:   cF.raceId,
		name:     cF.name,
		imageURL: cF.imageURL,
		uRL:      cF.uRL,
	}
}

func (cF classFile) ToMap() map[string]any {
	return map[string]any{
		"id":        cF.id,
		"race_id":   cF.raceId,
		"name":      cF.name,
		"image_url": cF.imageURL,
		"url":       cF.uRL,
	}
}

func (cF classFile) final() {
}

func NewClassFile(id string, raceId string, name string, imageURL string, uRL string) ClassFile {
	return classFile{
		id:       id,
		raceId:   raceId,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
