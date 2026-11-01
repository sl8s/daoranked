package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestIPFuncId(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(t, "userId1", i.Id())
}

func TestIPFuncUserId(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(t, "userId1", i.UserId())
}

func TestIPFuncUpdatedAt(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(t, time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), i.UpdatedAt())
}

func TestIPFuncIp(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(t, "192.152.32.21", i.Ip())
}

func TestIPFuncClone(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	clonedI := i.Clone()
	assert.True(t, i == clonedI)
}

func TestIPFuncToMap(t *testing.T) {
	// Success
	i := iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(t, map[string]any{
		"user_id":    "userId1",
		"updated_at": time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC),
		"ip":         "192.152.32.21",
	}, i.ToMap())
}

func TestIPFuncNewIP(t *testing.T) {
	// Success
	nI := NewIP("userId1", time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), "192.152.32.21")
	assert.Equal(
		t,
		iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		nI,
	)
}
