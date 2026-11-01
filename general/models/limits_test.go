package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLimitsFuncModels(t *testing.T) {
	// Success
	ls := &limits{
		array: []Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
	}
	assert.Equal(
		t,
		[]Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
		ls.Models(),
	)
}

func TestLimitsFuncSetModels(t *testing.T) {
	// Success
	ls := &limits{
		array: []Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
	}
	ls.SetModels([]Limit{
		limit{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		limit{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
	})
	assert.Equal(
		t,
		[]Limit{
			limit{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
		ls.array,
	)
}

func TestLimitsFuncClone(t *testing.T) {
	// Success
	ls := &limits{
		array: []Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
	}
	clonedLs := ls.Clone().(*limits)
	ls.array = append(ls.array, limit{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3})
	clonedLs.array[1] = limit{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3}
	assert.Equal(
		t,
		&limits{
			array: []Limit{
				limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
				limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
				limit{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			},
		},
		ls,
	)
	assert.Equal(
		t,
		&limits{
			array: []Limit{
				limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
				limit{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			},
		},
		clonedLs,
	)
}

func TestLimitsFuncToMaps(t *testing.T) {
	// Success
	ls := &limits{
		array: []Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		ls.ToMaps(),
	)
}

func TestLimitsFuncNewLimits(t *testing.T) {
	// Success
	nLs := NewLimits(
		[]Limit{
			limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
		},
	)
	assert.Equal(
		t,
		&limits{
			array: []Limit{
				limit{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
				limit{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), numberAttemptsUploadedFiles: 3},
			},
		},
		nLs,
	)
}
