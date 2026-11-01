package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestVersionsFuncModels(t *testing.T) {
	// Success
	vs := &versions{
		array: []Version{
			version{str: "id0"},
			version{str: "id1"},
		},
	}
	assert.Equal(
		t,
		[]Version{
			version{str: "id0"},
			version{str: "id1"},
		},
		vs.Models(),
	)
}

func TestVersionsFuncSetModels(t *testing.T) {
	// Success
	vs := &versions{
		array: []Version{
			version{str: "id0"},
			version{str: "id1"},
		},
	}
	vs.SetModels([]Version{
		version{str: "id2"},
		version{str: "id3"},
	})
	assert.Equal(
		t,
		[]Version{
			version{str: "id2"},
			version{str: "id3"},
		},
		vs.array,
	)
}

func TestVersionsFuncClone(t *testing.T) {
	// Success
	vs := &versions{
		array: []Version{
			version{str: "id0"},
			version{str: "id1"},
		},
	}
	clonedVs := vs.Clone().(*versions)
	vs.array = append(vs.array, version{str: "id2"})
	clonedVs.array[1] = version{str: "id3"}
	assert.Equal(
		t,
		&versions{
			array: []Version{
				version{str: "id0"},
				version{str: "id1"},
				version{str: "id2"},
			},
		},
		vs,
	)
	assert.Equal(
		t,
		&versions{
			array: []Version{
				version{str: "id0"},
				version{str: "id3"},
			},
		},
		clonedVs,
	)
}

func TestVersionsFuncToMaps(t *testing.T) {
	// Success
	vs := &versions{
		array: []Version{
			version{str: "id0"},
			version{str: "id1"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"version": "id0",
			},
			{
				"version": "id1",
			},
		},
		vs.ToMaps(),
	)
}

func TestVersionsFuncNewVersions(t *testing.T) {
	// Success
	nVs := NewVersions(
		[]Version{
			version{str: "id0"},
			version{str: "id1"},
		},
	)
	assert.Equal(
		t,
		&versions{
			array: []Version{
				version{str: "id0"},
				version{str: "id1"},
			},
		},
		nVs,
	)
}
