package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLifecycleRuleFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	lRFR := &lifecycleRuleFileRepository{}
	lRF := lRFR.FromMap(map[string]any{
		"first_creation_day":  1,
		"latest_creation_day": 9,
		"death_day":           10,
	})
	assert.Equal(t,
		lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		lRF,
	)
}

func TestLifecycleRuleFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	lRFR := &lifecycleRuleFileRepository{}
	lRsF := lRFR.FromMaps([]map[string]any{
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
	})
	assert.Equal(
		t,
		&lifecycleRulesFile{
			array: []LifecycleRuleFile{
				lifecycleRuleFile{firstCreationDay: 0, latestCreationDay: 9, deathDay: 10},
				lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
			},
		},
		lRsF,
	)
}

func TestLifecycleRuleFileRepositoryFuncNewLifecycleRuleFileRepository(t *testing.T) {
	// Success
	nLRFR := NewLifecycleRuleFileRepository()
	assert.Equal(t, &lifecycleRuleFileRepository{}, nLRFR)
}
