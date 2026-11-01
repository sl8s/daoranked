package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	cFR := &classFileRepository{}
	cF := cFR.FromMap(map[string]any{
		"id":        "id1",
		"race_id":   "raceId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		cF,
	)
}

func TestClassFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cFR := &classFileRepository{}
	csF := cFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"race_id":   "raceId",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"race_id":   "raceId",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{id: "id0", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{id: "id1", raceId: "raceId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		csF,
	)
}

func TestClassFileRepositoryFuncNewClassFileRepository(t *testing.T) {
	// Success
	nCFR := NewClassFileRepository()
	assert.Equal(t, &classFileRepository{}, nCFR)
}
