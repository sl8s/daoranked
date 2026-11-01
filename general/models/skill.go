package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Skill interface {
	smvgo.IModel
	LevelId() string
	ReferenceId() string
	final()
}

type skill struct {
	id          string
	levelId     string
	referenceId string
}

func (s skill) Id() string {
	return s.id
}

func (s skill) LevelId() string {
	return s.levelId
}

func (s skill) ReferenceId() string {
	return s.referenceId
}

func (s skill) Clone() smvgo.IModel {
	return skill{
		id:          s.id,
		levelId:     s.levelId,
		referenceId: s.referenceId,
	}
}

func (s skill) ToMap() map[string]any {
	return map[string]any{
		"id":           s.id,
		"level_id":     s.levelId,
		"reference_id": s.referenceId,
	}
}

func (s skill) final() {
}

func NewSkill(id string, levelId string, referenceId string) Skill {
	return skill{
		id:          id,
		levelId:     levelId,
		referenceId: referenceId,
	}
}
