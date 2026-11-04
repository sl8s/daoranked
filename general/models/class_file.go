package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type ClassFile interface {
	smvgo.IModel
	ClassId() string
	RaceId() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type classFile struct {
	classId  string
	raceId   string
	name     string
	imageURL string
	uRL      string
}

func (cF classFile) Id() string {
	return fmt.Sprintf("%s_%s", cF.classId, cF.raceId)
}

func (cF classFile) ClassId() string {
	return cF.classId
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
		classId:  cF.classId,
		raceId:   cF.raceId,
		name:     cF.name,
		imageURL: cF.imageURL,
		uRL:      cF.uRL,
	}
}

func (cF classFile) ToMap() map[string]any {
	return map[string]any{
		"class_id":  cF.classId,
		"race_id":   cF.raceId,
		"name":      cF.name,
		"image_url": cF.imageURL,
		"url":       cF.uRL,
	}
}

func (cF classFile) final() {
}

func NewClassFile(classId string, raceId string, name string, imageURL string, uRL string) ClassFile {
	return classFile{
		classId:  classId,
		raceId:   raceId,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
