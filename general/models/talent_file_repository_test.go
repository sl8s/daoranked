package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	tFR := &talentFileRepository{}
	tF := tFR.FromMap(map[string]any{
		"id":        "id1",
		"class_id":  "classId",
		"parent":    "parent",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		tF,
	)
}

func TestTalentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	tFR := &talentFileRepository{}
	tsF := tFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"class_id":  "classId",
			"parent":    "parent",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"class_id":  "classId",
			"parent":    "parent",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		tsF,
	)
}

func TestTalentFileRepositoryFuncNewTalentFileRepository(t *testing.T) {
	// Success
	nTFR := NewTalentFileRepository()
	assert.Equal(t, &talentFileRepository{}, nTFR)
}
