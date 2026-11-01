package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type LifecycleRulesFile[T LifecycleRuleFile] interface {
	smvgo.IModels[T]
	final()
}

type lifecycleRulesFile struct {
	array []LifecycleRuleFile
}

func (lRsF *lifecycleRulesFile) Models() []LifecycleRuleFile {
	return lRsF.array
}

func (lRsF *lifecycleRulesFile) SetModels(array []LifecycleRuleFile) {
	lRsF.array = array
}

func (lRsF *lifecycleRulesFile) Clone() smvgo.IModels[LifecycleRuleFile] {
	array := lRsF.array
	newArray := make([]LifecycleRuleFile, 0, len(array))
	for _, item := range array {
		newArray = append(newArray, item.Clone().(LifecycleRuleFile))
	}
	return &lifecycleRulesFile{array: newArray}
}

func (lRsF *lifecycleRulesFile) ToMaps() []map[string]any {
	array := lRsF.array
	mapsArray := make([]map[string]any, 0, len(array))
	for _, item := range array {
		mapsArray = append(mapsArray, item.ToMap())
	}
	return mapsArray
}

func (lRsF *lifecycleRulesFile) final() {
}

func NewLifecycleRulesFile(array []LifecycleRuleFile) LifecycleRulesFile[LifecycleRuleFile] {
	return &lifecycleRulesFile{
		array: array,
	}
}
