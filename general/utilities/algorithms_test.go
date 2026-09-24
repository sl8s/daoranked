package utilities

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAlgorithmsFuncHasPathSeparatorsFromStr(t *testing.T) {
	// Success
	assert.False(t, HasPathSeparatorsFromStr("q.json"))
	// First condition
	assert.True(t, HasPathSeparatorsFromStr("/path/q.json"))
	// Second condition
	assert.True(t, HasPathSeparatorsFromStr("C:\\path\\q.json"))
}

func TestAlgorithmsFuncNotHasSuffixFromStrAndSuffix(t *testing.T) {
	// Success
	assert.True(t, NotHasSuffixFromStrAndSuffix("q.json", ".txt"))
}
