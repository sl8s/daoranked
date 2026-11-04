package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClassFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	cFR := &classFileRepository{}
	cF := cFR.FromMap(map[string]any{
		"class_id":  "classId1",
		"race_id":   "raceId2",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
		cF,
	)
}

func TestClassFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	cFR := &classFileRepository{}
	csF := cFR.FromMaps([]map[string]any{
		{
			"class_id":  "classId0",
			"race_id":   "raceId2",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"class_id":  "classId1",
			"race_id":   "raceId2",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&classesFile{
			array: []ClassFile{
				classFile{classId: "classId0", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
				classFile{classId: "classId1", raceId: "raceId2", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
