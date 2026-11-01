package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	sFR := &specializationFileRepository{}
	sF := sFR.FromMap(map[string]any{
		"id":        "id1",
		"class_id":  "classId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		sF,
	)
}

func TestSpecializationFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	sFR := &specializationFileRepository{}
	ssF := sFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"class_id":  "classId",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"class_id":  "classId",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&specializationsFile{
			array: []SpecializationFile{
				specializationFile{id: "id0", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
				specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssF,
	)
}

func TestSpecializationFileRepositoryFuncNewSpecializationFileRepository(t *testing.T) {
	// Success
	nSFR := NewSpecializationFileRepository()
	assert.Equal(t, &specializationFileRepository{}, nSFR)
}
