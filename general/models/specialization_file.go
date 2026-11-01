package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SpecializationFile interface {
	smvgo.IModel
	ClassId() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type specializationFile struct {
	id       string
	classId  string
	name     string
	imageURL string
	uRL      string
}

func (sF specializationFile) Id() string {
	return sF.id
}

func (sF specializationFile) ClassId() string {
	return sF.classId
}

func (sF specializationFile) Name() string {
	return sF.name
}

func (sF specializationFile) ImageURL() string {
	return sF.imageURL
}

func (sF specializationFile) URL() string {
	return sF.uRL
}

func (sF specializationFile) Clone() smvgo.IModel {
	return specializationFile{
		id:       sF.id,
		classId:  sF.classId,
		name:     sF.name,
		imageURL: sF.imageURL,
		uRL:      sF.uRL,
	}
}

func (sF specializationFile) ToMap() map[string]any {
	return map[string]any{
		"id":        sF.id,
		"class_id":  sF.classId,
		"name":      sF.name,
		"image_url": sF.imageURL,
		"url":       sF.uRL,
	}
}

func (sF specializationFile) final() {
}

func NewSpecializationFile(id string, classId string, name string, imageURL string, uRL string) SpecializationFile {
	return specializationFile{
		id:       id,
		classId:  classId,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
