package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestLifecycleRuleFileFuncId(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	assert.Equal(t, "1", lRF.Id())
}

func TestLifecycleRuleFileFuncFirstCreationDay(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	assert.Equal(t, 1, lRF.FirstCreationDay())
}

func TestLifecycleRuleFileFuncLatestCreationDay(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	assert.Equal(t, 9, lRF.LatestCreationDay())
}

func TestLifecycleRuleFileFuncDeathDay(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	assert.Equal(t, 10, lRF.DeathDay())
}

func TestLifecycleRuleFileFuncClone(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	clonedLRF := lRF.Clone()
	assert.True(t, lRF == clonedLRF)
}

func TestLifecycleRuleFileFuncToMap(t *testing.T) {
	// Success
	lRF := lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10}
	assert.Equal(t, map[string]any{
		"first_creation_day":  1,
		"latest_creation_day": 9,
		"death_day":           10,
	}, lRF.ToMap())
}

func TestLifecycleRuleFileFuncNewLifecycleRuleFile(t *testing.T) {
	// Success
	nLRF := NewLifecycleRuleFile(1, 9, 10)
	assert.Equal(
		t,
		lifecycleRuleFile{firstCreationDay: 1, latestCreationDay: 9, deathDay: 10},
		nLRF,
	)
}
