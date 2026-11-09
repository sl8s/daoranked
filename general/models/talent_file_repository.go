package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type TalentFileRepository[T TalentFile, Y TalentsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type talentFileRepository struct {
}

func (tFR *talentFileRepository) Dispose() {
}

func (tFR *talentFileRepository) FromMap(m map[string]any) TalentFile {
	return talentFile{
		talentId:      smvgo.GetSafeValue[string](m, "talent_id", ""),
		classId:       smvgo.GetSafeValue[string](m, "class_id", ""),
		skillId:       smvgo.GetSafeValue[string](m, "skill_id", ""),
		requiredLevel: smvgo.GetSafeValue[int](m, "required_level", -1),
		requiredStats: smvgo.GetSafeValue[string](m, "required_stats", ""),
		parent:        smvgo.GetSafeValue[string](m, "parent", ""),
		name:          smvgo.GetSafeValue[string](m, "name", ""),
		imageURL:      smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:           smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (tFR *talentFileRepository) FromMaps(ms []map[string]any) TalentsFile[TalentFile] {
	array := make([]TalentFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, tFR.FromMap(m))
	}
	return &talentsFile{array: array}
}

func (tFR *talentFileRepository) final() {
}

func NewTalentFileRepository() TalentFileRepository[TalentFile, TalentsFile[TalentFile]] {
	return &talentFileRepository{}
}
