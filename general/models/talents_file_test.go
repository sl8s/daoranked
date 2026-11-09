package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentsFileFuncModels(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		tsF.Models(),
	)
}

func TestTalentsFileFuncSetModels(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	tsF.SetModels([]TalentFile{
		talentFile{talentId: "talentId2", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		talentFile{talentId: "talentId3", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
	})
	assert.Equal(
		t,
		[]TalentFile{
			talentFile{talentId: "talentId2", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId3", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
		tsF.array,
	)
}

func TestTalentsFileFuncClone(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	clonedTsF := tsF.Clone().(*talentsFile)
	tsF.array = append(tsF.array, talentFile{talentId: "talentId2", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"})
	clonedTsF.array[1] = talentFile{talentId: "talentId3", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{talentId: "talentId2", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		tsF,
	)
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{talentId: "talentId3", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		clonedTsF,
	)
}

func TestTalentsFileFuncToMaps(t *testing.T) {
	// Success
	tsF := &talentsFile{
		array: []TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	}
	assert.Equal(
		t,
		[]map[string]any{
			{
				"talent_id":      "talentId0",
				"class_id":       "classId",
				"skill_id":       "skillId",
				"required_level": 1,
				"required_stats": "requiredStats",
				"parent":         "parent",
				"name":           "name",
				"image_url":      "imageURL",
				"url":            "uRL",
			},
			{
				"talent_id":      "talentId1",
				"class_id":       "classId",
				"skill_id":       "skillId",
				"required_level": 1,
				"required_stats": "requiredStats",
				"parent":         "parent",
				"name":           "name",
				"image_url":      "imageURL",
				"url":            "uRL",
			},
		},
		tsF.ToMaps(),
	)
}

func TestTalentsFileFuncNewTalentsFile(t *testing.T) {
	// Success
	nTsF := NewTalentsFile(
		[]TalentFile{
			talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		},
	)
	assert.Equal(
		t,
		&talentsFile{
			array: []TalentFile{
				talentFile{talentId: "talentId0", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
				talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
			},
		},
		nTsF,
	)
}
