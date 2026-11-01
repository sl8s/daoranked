package models

import (
	"fmt"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type LifecycleRuleFile interface {
	smvgo.IModel
	FirstCreationDay() int
	LatestCreationDay() int
	DeathDay() int
	final()
}

type lifecycleRuleFile struct {
	firstCreationDay  int
	latestCreationDay int
	deathDay          int
}

func (lRF lifecycleRuleFile) Id() string {
	return fmt.Sprintf("%d", lRF.firstCreationDay)
}

func (lRF lifecycleRuleFile) FirstCreationDay() int {
	return lRF.firstCreationDay
}

func (lRF lifecycleRuleFile) LatestCreationDay() int {
	return lRF.latestCreationDay
}

func (lRF lifecycleRuleFile) DeathDay() int {
	return lRF.deathDay
}

func (lRF lifecycleRuleFile) Clone() smvgo.IModel {
	return lifecycleRuleFile{
		firstCreationDay:  lRF.firstCreationDay,
		latestCreationDay: lRF.latestCreationDay,
		deathDay:          lRF.deathDay,
	}
}

func (lRF lifecycleRuleFile) ToMap() map[string]any {
	return map[string]any{
		"first_creation_day":  lRF.firstCreationDay,
		"latest_creation_day": lRF.latestCreationDay,
		"death_day":           lRF.deathDay,
	}
}

func (lRF lifecycleRuleFile) final() {
}

func NewLifecycleRuleFile(firstCreationDay int, latestCreationDay int, deathDay int) LifecycleRuleFile {
	return lifecycleRuleFile{
		firstCreationDay:  firstCreationDay,
		latestCreationDay: latestCreationDay,
		deathDay:          deathDay,
	}
}
