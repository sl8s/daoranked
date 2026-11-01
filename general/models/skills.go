package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type Skills[T Skill] interface {
	smvgo.IModels[T]
	final()
}

type skills struct {
	array []Skill
}

func (ss *skills) Models() []Skill {
	return ss.array
}

func (ss *skills) SetModels(array []Skill) {
	ss.array = array
}

func (ss *skills) Clone() smvgo.IModels[Skill] {
	array := ss.array
	newArray := make([]Skill, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(Skill))
	}
	return &skills{array: newArray}
}

func (ss *skills) ToMaps() []map[string]any {
	array := ss.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (ss *skills) final() {
}

func NewSkills(array []Skill) Skills[Skill] {
	return &skills{
		array: array,
	}
}
