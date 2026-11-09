package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type SkillFileRepository[T SkillFile, Y SkillsFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type skillFileRepository struct {
}

func (sFR *skillFileRepository) Dispose() {
}

func (sFR *skillFileRepository) FromMap(m map[string]any) SkillFile {
	return skillFile{
		id:       smvgo.GetSafeValue[string](m, "id", ""),
		parent:   smvgo.GetSafeValue[string](m, "parent", ""),
		name:     smvgo.GetSafeValue[string](m, "name", ""),
		imageURL: smvgo.GetSafeValue[string](m, "image_url", ""),
		uRL:      smvgo.GetSafeValue[string](m, "url", ""),
	}
}

func (sFR *skillFileRepository) FromMaps(ms []map[string]any) SkillsFile[SkillFile] {
	array := make([]SkillFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, sFR.FromMap(m))
	}
	return &skillsFile{array: array}
}

func (sFR *skillFileRepository) final() {
}

func NewSkillFileRepository() SkillFileRepository[SkillFile, SkillsFile[SkillFile]] {
	return &skillFileRepository{}
}
