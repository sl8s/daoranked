package utilities

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestAlgorithmsFuncGetStringFromSizeAndStr(t *testing.T) {
	// Success
	assert.Equal(t, "\nHelloWorld", GetStringFromSizeAndStr(10, "HelloWorld"))
	// First condition
	assert.Equal(t, "HelloWorld", GetStringFromSizeAndStr(0, "HelloWorld"))
}

func TestAlgorithmsFuncGetDefaultTime(t *testing.T) {
	// Success
	assert.Equal(t, time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC), GetDefaultTime())
}

func TestAlgorithmsFuncGetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt(t *testing.T) {
	// Success
	assert.Equal(t, -1, GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt("-1", 10))
	// First condition
	assert.Equal(t, 10, GetDefaultIntIfNotExistTypeIntFromStrAndDefaultInt("-1HelloWorld", 10))
}

func TestAlgorithmsFuncGetDefaultTimeIfNotExistTypeIntFromStr(t *testing.T) {
	// Success
	assert.Equal(t, time.Date(2026, time.August, 27, 4, 38, 47, 0, time.UTC), GetDefaultTimeIfNotExistTypeIntFromStr("1787805527"))
	// First condition
	assert.Equal(t, time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC), GetDefaultTimeIfNotExistTypeIntFromStr("1787805527qw"))
}

func TestAlgorithmsFuncGetDefaultFloatIfNotExistTypeFloatFromStrAndDefaultFloat(t *testing.T) {
	// Success
	assert.Equal(t, 10.42, GetDefaultFloatIfNotExistTypeFloatFromStrAndDefaultFloat("10.42", 4.20))
	// First condition
	assert.Equal(t, 4.20, GetDefaultFloatIfNotExistTypeFloatFromStrAndDefaultFloat("10.42qws", 4.20))
}

func TestAlgorithmsFuncDeterminingTheTimeFromLayoutAndAt(t *testing.T) {
	// Success
	assert.Equal(t, time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC), DeterminingTheTimeFromLayoutAndAt(time.RFC3339, "2006-01-02T15:04:05Z"))
	// First condition
	assert.Equal(t, time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC), DeterminingTheTimeFromLayoutAndAt(time.RFC3339, "2006|-01-02T15:04:05Z"))
}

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
