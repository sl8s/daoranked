package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Specialization interface {
	smvgo.IModel
	CharacterId() string
	ReferenceId() string
	final()
}

type specialization struct {
	id          string
	characterId string
	referenceId string
}

func (s specialization) Id() string {
	return s.id
}

func (s specialization) CharacterId() string {
	return s.characterId
}

func (s specialization) ReferenceId() string {
	return s.referenceId
}

func (s specialization) Clone() smvgo.IModel {
	return specialization{
		id:          s.id,
		characterId: s.characterId,
		referenceId: s.referenceId,
	}
}

func (s specialization) ToMap() map[string]any {
	return map[string]any{
		"id":           s.id,
		"character_id": s.characterId,
		"reference_id": s.referenceId,
	}
}

func (s specialization) final() {
}

func NewSpecialization(id string, characterId string, referenceId string) Specialization {
	return specialization{
		id:          id,
		characterId: characterId,
		referenceId: referenceId,
	}
}
