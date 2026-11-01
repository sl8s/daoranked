package models

import (
	"general/utilities"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"time"
)

type CharacterRepository[T Character, Y Characters[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type characterRepository struct {
}

func (cR *characterRepository) Dispose() {
}

func (cR *characterRepository) FromMap(m map[string]any) Character {
	return character{
		id:        smvgo.GetSafeValue[string](m, "id", ""),
		userId:    smvgo.GetSafeValue[string](m, "user_id", ""),
		iteration: smvgo.GetSafeValue[int](m, "iteration", -1),
		createdAt: smvgo.GetSafeValue[time.Time](m, "created_at", utilities.GetDefaultTime()),
		deadAt:    smvgo.GetSafeValue[time.Time](m, "dead_at", utilities.GetDefaultTime()),
		genderId:  smvgo.GetSafeValue[string](m, "gender_id", ""),
		raceId:    smvgo.GetSafeValue[string](m, "race_id", ""),
		classId:   smvgo.GetSafeValue[string](m, "class_id", ""),
		originId:  smvgo.GetSafeValue[string](m, "origin_id", ""),
	}
}

func (cR *characterRepository) FromMaps(ms []map[string]any) Characters[Character] {
	array := make([]Character, 0, len(ms))
	for _, m := range ms {
		array = append(array, cR.FromMap(m))
	}
	return &characters{array: array}
}

func (cR *characterRepository) final() {
}

func NewCharacterRepository() CharacterRepository[Character, Characters[Character]] {
	return &characterRepository{}
}
