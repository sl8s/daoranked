package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestVersionRepositoryFuncFromMap(t *testing.T) {
	// Success
	vR := &versionRepository{}
	v := vR.FromMap(map[string]any{"version": "id1"})
	assert.Equal(t,
		version{str: "id1"},
		v,
	)
}

func TestVersionRepositoryFuncFromMaps(t *testing.T) {
	// Success
	vR := &versionRepository{}
	vs := vR.FromMaps([]map[string]any{
		{
			"version": "id0",
		},
		{
			"version": "id1",
		},
	})
	assert.Equal(
		t,
		&versions{
			array: []Version{
				version{str: "id0"},
				version{str: "id1"},
			},
		},
		vs,
	)
}

func TestVersionRepositoryFuncNewVersionRepository(t *testing.T) {
	// Success
	nVR := NewVersionRepository()
	assert.Equal(t, &versionRepository{}, nVR)
}
