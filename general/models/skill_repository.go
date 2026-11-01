package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkillRepository[T Skill, Y Skills[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type skillRepository struct {
}

func (sR *skillRepository) Dispose() {
}

func (sR *skillRepository) FromMap(m map[string]any) Skill {
	return skill{
		id:          smvgo.GetSafeValue[string](m, "id", ""),
		levelId:     smvgo.GetSafeValue[string](m, "level_id", ""),
		referenceId: smvgo.GetSafeValue[string](m, "reference_id", ""),
	}
}

func (sR *skillRepository) FromMaps(ms []map[string]any) Skills[Skill] {
	array := make([]Skill, 0, len(ms))
	for _, m := range ms {
		array = append(array, sR.FromMap(m))
	}
	return &skills{array: array}
}

func (sR *skillRepository) final() {
}

func NewSkillRepository() SkillRepository[Skill, Skills[Skill]] {
	return &skillRepository{}
}
