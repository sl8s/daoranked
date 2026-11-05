package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	tFR := &talentFileRepository{}
	tF := tFR.FromMap(map[string]any{
		"talent_id": "talentId1",
		"class_id":  "classId",
		"parent":    "parent",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		talentFile{talentId: "talentId1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		tF,
	)
}

func TestTalentFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	tFR := &talentFileRepository{}
	tsF := tFR.FromMaps([]map[string]any{
		{
			"talent_id": "talentId0",
			"class_id":  "classId",
			"parent":    "parent",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"talent_id": "talentId1",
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
				talentFile{talentId: "talentId0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{talentId: "talentId1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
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
