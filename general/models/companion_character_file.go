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
	final()
}

type companionCharacterFile struct {
	id       string
	name     string
	genderId string
	raceId   string
	classId  string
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

func (cCF companionCharacterFile) Clone() smvgo.IModel {
	return companionCharacterFile{
		id:       cCF.id,
		name:     cCF.name,
		genderId: cCF.genderId,
		raceId:   cCF.raceId,
		classId:  cCF.classId,
	}
}

func (cCF companionCharacterFile) ToMap() map[string]any {
	return map[string]any{
		"id":        cCF.id,
		"name":      cCF.name,
		"gender_id": cCF.genderId,
		"race_id":   cCF.raceId,
		"class_id":  cCF.classId,
	}
}

func (cCF companionCharacterFile) final() {
}
