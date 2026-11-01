package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestIPsFuncModels(t *testing.T) {
	// Success
	is := &iPs{
		array: []IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
	}
	assert.Equal(
		t,
		[]IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
		is.Models(),
	)
}

func TestIPsFuncSetModels(t *testing.T) {
	// Success
	is := &iPs{
		array: []IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
	}
	is.SetModels([]IP{
		iP{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		iP{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
	})
	assert.Equal(
		t,
		[]IP{
			iP{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
		is.array,
	)
}

func TestIPsFuncClone(t *testing.T) {
	// Success
	is := &iPs{
		array: []IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
	}
	clonedIs := is.Clone().(*iPs)
	is.array = append(is.array, iP{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"})
	clonedIs.array[1] = iP{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"}
	assert.Equal(
		t,
		&iPs{
			array: []IP{
				iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
				iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
				iP{userId: "userId2", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			},
		},
		is,
	)
	assert.Equal(
		t,
		&iPs{
			array: []IP{
				iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
				iP{userId: "userId3", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			},
		},
		clonedIs,
	)
}

func TestIPsFuncToMaps(t *testing.T) {
	// Success
	iPs := &iPs{
		array: []IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		iPs.ToMaps(),
	)
}

func TestIPsFuncNewIPs(t *testing.T) {
	// Success
	nIPs := NewIPs(
		[]IP{
			iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
		},
	)
	assert.Equal(
		t,
		&iPs{
			array: []IP{
				iP{userId: "userId0", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
				iP{userId: "userId1", updatedAt: time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), ip: "192.152.32.21"},
			},
		},
		nIPs,
	)
}
