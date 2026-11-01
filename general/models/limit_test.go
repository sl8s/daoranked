package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLimitFuncId(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(t, "userId", l.Id())
}

func TestLimitFuncUserId(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(t, "userId", l.UserId())
}

func TestLimitFuncUpdatedAt(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), l.UpdatedAt())
}

func TestLimitFuncNumberAttemptsUploadedFiles(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(t, 3, l.NumberAttemptsUploadedFiles())
}

func TestLimitFuncClone(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	clonedL := l.Clone()
	assert.True(t, l == clonedL)
}

func TestLimitFuncToMap(t *testing.T) {
	// Success
	l := limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(t, map[string]any{
		"user_id":                        "userId",
		"updated_at":                     time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"number_attempts_uploaded_files": 3,
	}, l.ToMap())
}

func TestLimitFuncNewLimit(t *testing.T) {
	// Success
	nL := NewLimit("userId", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), 3)
	assert.Equal(
		t,
		limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		nL,
	)
}
