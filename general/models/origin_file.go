package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type OriginFile interface {
	smvgo.IModel
	OriginId() string
	RaceId() string
	ClassId() string
	Name() string
	ImageURL() string
	URL() string
	final()
}

type originFile struct {
	originId string
	raceId   string
	classId  string
	name     string
	imageURL string
	uRL      string
}

func (oF originFile) Id() string {
	return fmt.Sprintf("%s_%s_%s", oF.originId, oF.raceId, oF.classId)
}

func (oF originFile) OriginId() string {
	return oF.originId
}

func (oF originFile) RaceId() string {
	return oF.raceId
}

func (oF originFile) ClassId() string {
	return oF.classId
}

func (oF originFile) Name() string {
	return oF.name
}

func (oF originFile) ImageURL() string {
	return oF.imageURL
}

func (oF originFile) URL() string {
	return oF.uRL
}

func (oF originFile) Clone() smvgo.IModel {
	return originFile{
		originId: oF.originId,
		raceId:   oF.raceId,
		classId:  oF.classId,
		name:     oF.name,
		imageURL: oF.imageURL,
		uRL:      oF.uRL,
	}
}

func (oF originFile) ToMap() map[string]any {
	return map[string]any{
		"origin_id": oF.originId,
		"race_id":   oF.raceId,
		"class_id":  oF.classId,
		"name":      oF.name,
		"image_url": oF.imageURL,
		"url":       oF.uRL,
	}
}

func (oF originFile) final() {
}

func NewOriginFile(originId string, raceId string, classId string, name string, imageURL string, uRL string) OriginFile {
	return originFile{
		originId: originId,
		raceId:   raceId,
		classId:  classId,
		name:     name,
		imageURL: imageURL,
		uRL:      uRL,
	}
}
