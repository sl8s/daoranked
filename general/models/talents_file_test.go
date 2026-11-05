package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentsFileFuncModels(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		tsF.Models(),
	)
}

func TestTalentsFileFuncSetModels(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	tsF.SetModels([]TalentFile{
		talentFile{id: "id2", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		talentFile{id: "id3", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]TalentFile{
			talentFile{id: "id2", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id3", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		tsF.array,
	)
}

func TestTalentsFileFuncClone(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedTsF := tsF.Clone().(*talentsFile)
	tsF.array = append(tsF.array, talentFile{id: "id2", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedTsF.array[1] = talentFile{id: "id3", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{id: "id2", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		tsF,
	)
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{id: "id3", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedTsF,
	)
}

func TestTalentsFileFuncToMaps(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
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
		},
		tsF.ToMaps(),
	)
}

func TestTalentsFileFuncNewTalentsFile(t *testing.T) {
	// Success
	nTsF := NewTalentsFile(
		[]TalentFile{
			talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{id: "id0", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nTsF,
	)
}
