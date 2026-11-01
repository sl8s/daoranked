package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLifecycleRulesFileFuncModels(t *testing.T) {
	// Success
	lRsF := &lifecycleRulesFile{
		array: []LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
	}
	assert.Equal(
		t,
		[]LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
		lRsF.Models(),
	)
}

func TestLifecycleRulesFileFuncSetModels(t *testing.T) {
	// Success
	lRsF := &lifecycleRulesFile{
		array: []LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
	}
	lRsF.SetModels([]LifecycleRuleFile{
		lifecycleRuleFile{firstCreationDay: 2, latestCreationDay: 9, deathDay: 10},
		lifecycleRuleFile{firstCreationDay: 3, latestCreationDay: 9, deathDay: 10},
	})
	assert.Equal(
		t,
		[]LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 2, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 3, latestCreationDay: 9, deathDay: 10},
		},
		lRsF.array,
	)
}

func TestLifecycleRulesFileFuncClone(t *testing.T) {
	// Success
	lRsF := &lifecycleRulesFile{
		array: []LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
	}
	clonedLRsF := lRsF.Clone().(*lifecycleRulesFile)
	lRsF.array = append(lRsF.array, lifecycleRuleFile{firstCreationDay: 2, latestCreationDay: 9, deathDay: 10})
	clonedLRsF.array[1] = lifecycleRuleFile{firstCreationDay: 3, latestCreationDay: 9, deathDay: 10}
	assert.Equal(
		t,
		&lifecycleRulesFile{
			array: []LifecycleRuleFile{
				lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
				lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
				lifecycleRuleFile{firstCreationDay: 2, latestCreationDay: 9, deathDay: 10},
			},
		},
		lRsF,
	)
	assert.Equal(
		t,
		&lifecycleRulesFile{
			array: []LifecycleRuleFile{
				lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
				lifecycleRuleFile{firstCreationDay: 3, latestCreationDay: 9, deathDay: 10},
			},
		},
		clonedLRsF,
	)
}

func TestLifecycleRulesFileFuncToMaps(t *testing.T) {
	// Success
	lRsF := &lifecycleRulesFile{
		array: []LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"first_creation_day":  0,
				"latest_creation_day": 9,
				"death_day":           10,
			},
			{
				"first_creation_day":  1,
				"latest_creation_day": 9,
				"death_day":           10,
			},
		},
		lRsF.ToMaps(),
	)
}

func TestLifecycleRulesFileFuncNewLifecycleRulesFile(t *testing.T) {
	// Success
	nLRsF := NewLifecycleRulesFile(
		[]LifecycleRuleFile{
			lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
			lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		},
	)
	assert.Equal(
		t,
		&lifecycleRulesFile{
			array: []LifecycleRuleFile{
				lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
				lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
			},
		},
		nLRsF,
	)
}
