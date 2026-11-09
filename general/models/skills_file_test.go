package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillsFileFuncModels(t *testing.T) {
	// Success
	ssF := &skillsFile{
		array: []SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssF.Models(),
	)
}

func TestSkillsFileFuncSetModels(t *testing.T) {
	// Success
	ssF := &skillsFile{
		array: []SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	ssF.SetModels([]SkillFile{
		skillFile{id: "id2", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		skillFile{id: "id3", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]SkillFile{
			skillFile{id: "id2", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id3", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		ssF.array,
	)
}

func TestSkillsFileFuncClone(t *testing.T) {
	// Success
	ssF := &skillsFile{
		array: []SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedSsF := ssF.Clone().(*skillsFile)
	ssF.array = append(ssF.array, skillFile{id: "id2", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedSsF.array[1] = skillFile{id: "id3", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&skillsFile{
			array: []SkillFile{
				skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				skillFile{id: "id2", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		ssF,
	)
	assert.Equal(
		t,
		&skillsFile{
			array: []SkillFile{
				skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				skillFile{id: "id3", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedSsF,
	)
}

func TestSkillsFileFuncToMaps(t *testing.T) {
	// Success
	ssF := &skillsFile{
		array: []SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		ssF.ToMaps(),
	)
}

func TestSkillsFileFuncNewSkillsFile(t *testing.T) {
	// Success
	nSsF := NewSkillsFile(
		[]SkillFile{
			skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&skillsFile{
			array: []SkillFile{
				skillFile{id: "id0", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nSsF,
	)
}
