package models

import (
	"github.com/sl8s/smv/packages/smvgo/v2"
)

// No add to database and read from file
type LifecycleRuleFileRepository[T LifecycleRuleFile, Y LifecycleRulesFile[T]] interface {
	smvgo.IModelRepository[T, Y]
	final()
}

type lifecycleRuleFileRepository struct {
}

func (lRFR *lifecycleRuleFileRepository) Dispose() {
}

func (lRFR *lifecycleRuleFileRepository) FromMap(m map[string]any) LifecycleRuleFile {
	return lifecycleRuleFile{
		firstCreationDay:  smvgo.GetSafeValue[int](m, "first_creation_day", -1),
		latestCreationDay: smvgo.GetSafeValue[int](m, "latest_creation_day", -1),
		deathDay:          smvgo.GetSafeValue[int](m, "death_day", -1),
	}
}

func (lRFR *lifecycleRuleFileRepository) FromMaps(ms []map[string]any) LifecycleRulesFile[LifecycleRuleFile] {
	array := make([]LifecycleRuleFile, 0, len(ms))
	for _, m := range ms {
		array = append(array, lRFR.FromMap(m))
	}
	return &lifecycleRulesFile{array: array}
}

func (lRFR *lifecycleRuleFileRepository) final() {
}

func NewLifecycleRuleFileRepository() LifecycleRuleFileRepository[LifecycleRuleFile, LifecycleRulesFile[LifecycleRuleFile]] {
	return &lifecycleRuleFileRepository{}
}
