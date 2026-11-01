package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type TalentRepository[T Talent, Y Talents[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type talentRepository struct {
}

func (tR *talentRepository) Dispose() {
}

func (tR *talentRepository) FromMap(m map[string]any) Talent {
	return talent{
		id:          smvgo.GetSafeValue[string](m, "id", ""),
		levelId:     smvgo.GetSafeValue[string](m, "level_id", ""),
		referenceId: smvgo.GetSafeValue[string](m, "reference_id", ""),
	}
}

func (tR *talentRepository) FromMaps(ms []map[string]any) Talents[Talent] {
	array := make([]Talent, 0, len(ms))
	for _, m := range ms {
		array = append(array, tR.FromMap(m))
	}
	return &talents{array: array}
}

func (tR *talentRepository) final() {
}

func NewTalentRepository() TalentRepository[Talent, Talents[Talent]] {
	return &talentRepository{}
}
