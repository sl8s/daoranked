package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillFileRepositoryFuncFromMap(t *testing.T) {
	// Success
	sFR := &skillFileRepository{}
	sF := sFR.FromMap(map[string]any{
		"id":        "id1",
		"parent":    "parent",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	})
	assert.Equal(t,
		skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		sF,
	)
}

func TestSkillFileRepositoryFuncFromMaps(t *testing.T) {
	// Success
	sFR := &skillFileRepository{}
	ssF := sFR.FromMaps([]map[string]any{
		{
			"id":        "id0",
			"parent":    "parent",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
		{
			"id":        "id1",
			"parent":    "parent",
			"name":      "name",
			"image_url": "imageURL",
			"url":       "uRL",
		},
	})
	assert.Equal(
		t,
		&skillsFile{
			array: []SkillFile{
				skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssF,
	)
}

func TestSkillFileRepositoryFuncNewSkillFileRepository(t *testing.T) {
	// Success
	nSFR := NewSkillFileRepository()
	assert.Equal(t, &skillFileRepository{}, nSFR)
}
