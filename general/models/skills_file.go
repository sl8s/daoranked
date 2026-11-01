package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type SkillsFile[T SkillFile] interface {
	smvgo.IModels[T]
	final()
}

type skillsFile struct {
	array []SkillFile
}

func (ssF *skillsFile) Models() []SkillFile {
	return ssF.array
}

func (ssF *skillsFile) SetModels(array []SkillFile) {
	ssF.array = array
}

func (ssF *skillsFile) Clone() smvgo.IModels[SkillFile] {
	array := ssF.array
	newArray := make([]SkillFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(SkillFile))
	}
	return &skillsFile{array: newArray}
}

func (ssF *skillsFile) ToMaps() []map[string]any {
	array := ssF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ssF *skillsFile) final() {
}

func NewSkillsFile(array []SkillFile) SkillsFile[SkillFile] {
	return &skillsFile{
		array: array,
	}
}
