package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCoincidenceFuncId(t *testing.T) {
	// Success
	c := coincidence{hasMatched: false}
	assert.Equal(t, "false", c.Id())
}

func TestCoincidenceFuncHasMatched(t *testing.T) {
	// Success
	c := coincidence{hasMatched: false}
	assert.Equal(t, "false", c.HasMatched())
}

func TestCoincidenceFuncClone(t *testing.T) {
	// Success
	c := coincidence{hasMatched: false}
	clonedC := c.Clone()
	assert.True(t, c == clonedC)
}

func TestCoincidenceFuncToMap(t *testing.T) {
	// Success
	c := coincidence{hasMatched: false}
	assert.Equal(t, map[string]any{"has_matched": false}, c.ToMap())
}

func TestCoincidenceFuncNewCoincidence(t *testing.T) {
	// Success
	nC := NewCoincidence(false)
	assert.Equal(
		t,
		coincidence{hasMatched: false},
		nC,
	)
}
