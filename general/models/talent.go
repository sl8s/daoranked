package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Talent interface {
	smvgo.IModel
	LevelId() string
	ReferenceId() string
	final()
}

type talent struct {
	id          string
	levelId     string
	referenceId string
}

func (t talent) Id() string {
	return t.id
}

func (t talent) LevelId() string {
	return t.levelId
}

func (t talent) ReferenceId() string {
	return t.referenceId
}

func (t talent) Clone() smvgo.IModel {
	return talent{
		id:          t.id,
		levelId:     t.levelId,
		referenceId: t.referenceId,
	}
}

func (t talent) ToMap() map[string]any {
	return map[string]any{
		"id":           t.id,
		"level_id":     t.levelId,
		"reference_id": t.referenceId,
	}
}

func (t talent) final() {
}

func NewTalent(id string, levelId string, referenceId string) Talent {
	return talent{
		id:          id,
		levelId:     levelId,
		referenceId: referenceId,
	}
}
