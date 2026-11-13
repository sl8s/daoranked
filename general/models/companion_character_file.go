package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type CompanionCharacterFile interface {
	smvgo.IModel
	Name() string
	GenderId() string
	RaceId() string
	ClassId() string
	ImageURL() string
	URL() string
	final()
}

type companionCharacterFile struct {
	id       string
	name     string
	genderId string
	raceId   string
	classId  string
	imageURL string
	uRL      string
}

func (cCF companionCharacterFile) Id() string {
	return cCF.id
}

func (cCF companionCharacterFile) Name() string {
	return cCF.name
}

func (cCF companionCharacterFile) GenderId() string {
	return cCF.genderId
}

func (cCF companionCharacterFile) RaceId() string {
	return cCF.raceId
}

func (cCF companionCharacterFile) ClassId() string {
	return cCF.classId
}

func (cCF companionCharacterFile) ImageURL() string {
	return cCF.imageURL
}

func (cCF companionCharacterFile) URL() string {
	return cCF.uRL
}

func (cCF companionCharacterFile) Clone() smvgo.IModel {
	return companionCharacterFile{
		id:       cCF.id,
		name:     cCF.name,
		genderId: cCF.genderId,
		raceId:   cCF.raceId,
		classId:  cCF.classId,
		imageURL: cCF.imageURL,
		uRL:      cCF.uRL,
	}
}

func (cCF companionCharacterFile) ToMap() map[string]any {
	return map[string]any{
		"id":        cCF.id,
		"name":      cCF.name,
		"gender_id": cCF.genderId,
		"race_id":   cCF.raceId,
		"class_id":  cCF.classId,
		"image_url": cCF.imageURL,
		"url":       cCF.uRL,
	}
}

func (cCF companionCharacterFile) final() {
}
