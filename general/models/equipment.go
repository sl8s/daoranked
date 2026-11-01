package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Equipment interface {
	smvgo.IModel
	LevelId() string
	ReferenceId() string
	Index() int
	final()
}

type equipment struct {
	id          string
	levelId     string
	referenceId string
	index       int
}

func (e equipment) Id() string {
	return e.id
}

func (e equipment) LevelId() string {
	return e.levelId
}

func (e equipment) ReferenceId() string {
	return e.referenceId
}

func (e equipment) Index() int {
	return e.index
}

func (e equipment) Clone() smvgo.IModel {
	return equipment{
		id:          e.id,
		levelId:     e.levelId,
		referenceId: e.referenceId,
		index:       e.index,
	}
}

func (e equipment) ToMap() map[string]any {
	return map[string]any{
		"id":           e.id,
		"level_id":     e.levelId,
		"reference_id": e.referenceId,
		"index":        e.index,
	}
}

func (e equipment) final() {
}

func NewEquipment(id string, levelId string, referenceId string, index int) Equipment {
	return equipment{
		id:          id,
		levelId:     levelId,
		referenceId: referenceId,
		index:       index,
	}
}
