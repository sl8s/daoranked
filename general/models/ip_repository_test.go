package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestIPRepositoryFuncFromMap(t *testing.T) {
	// Success
	iR := &iPRepository{}
	i := iR.FromMap(map[string]any{
		"user_id":    "userId1",
		"updated_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"ip":         "192.152.32.21",
	})
	assert.Equal(t,
		iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		i,
	)
}

func TestIPRepositoryFuncFromMaps(t *testing.T) {
	// Success
	iR := &iPRepository{}
	is := iR.FromMaps([]map[string]any{
		{
			"user_id":    "userId0",
			"updated_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"ip":         "192.152.32.21",
		},
		{
			"user_id":    "userId1",
			"updated_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
			"ip":         "192.152.32.21",
		},
	})
	assert.Equal(
		t,
		&iPs{
			array: []IP{
				iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
				iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			},
		},
		is,
	)
}

func TestIPRepositoryFuncNewIPRepository(t *testing.T) {
	// Success
	nIR := NewIPRepository()
	assert.Equal(t, &iPRepository{}, nIR)
}
