package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLimitRepositoryFuncFromMap(t *testing.T) {
	// Success
	lR := &limitRepository{}
	l := lR.FromMap(map[string]any{
		"user_id":                        "userId",
		"updated_at":                     time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"number_attempts_uploaded_files": 3,
	})
	assert.Equal(t,
		limit{userId: "userId", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		l,
	)
}

func TestLimitRepositoryFuncFromMaps(t *testing.T) {
	// Success
	lR := &limitRepository{}
	ls := lR.FromMaps([]map[string]any{
		{
			"user_id":                        "userId0",
			"updated_at":                     time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"number_attempts_uploaded_files": 3,
		},
		{
			"user_id":                        "userId1",
			"updated_at":                     time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"number_attempts_uploaded_files": 3,
		},
	})
	assert.Equal(
		t,
		&limits{
			array: []Limit{
				limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
				limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			},
		},
		ls,
	)
}

func TestLimitRepositoryFuncNewLimitRepository(t *testing.T) {
	// Success
	nLR := NewLimitRepository()
	assert.Equal(t, &limitRepository{}, nLR)
}
