package utilities

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAlgorithmsFuncGetNewStrIfNotHasPathSeparators(t *testing.T) {
	// Success
	assert.Equal(t, "/mypackage/q.json", GetNewStrIfNotHasPathSeparators("q.json", "/mypackage/q.json"))
	// First condition
	assert.Equal(t, "/path/q.json", GetNewStrIfNotHasPathSeparators("/path/q.json", "/mypackage/q.json"))
	// Second condition
	assert.Equal(t, "C:\\path\\q.json", GetNewStrIfNotHasPathSeparators("C:\\path\\q.json", "C:\\mypackage\\q.json"))
}
