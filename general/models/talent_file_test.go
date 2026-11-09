package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentFileFuncId(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "talentId1_classId", tF.Id())
}

func TestTalentFileFuncTalentId(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "talentId1", tF.TalentId())
}

func TestTalentFileFuncClassId(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId", tF.ClassId())
}

func TestTalentFileFuncSkillId(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "skillId", tF.SkillId())
}

func TestTalentFileFuncRequiredLevel(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, 1, tF.RequiredLevel())
}

func TestTalentFileFuncRequiredStats(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "requiredStats", tF.RequiredStats())
}

func TestTalentFileFuncParent(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "parent", tF.Parent())
}

func TestTalentFileFuncName(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", tF.Name())
}

func TestTalentFileFuncImageURL(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", tF.ImageURL())
}

func TestTalentFileFuncURL(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", tF.URL())
}

func TestTalentFileFuncClone(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedTF := tF.Clone()
	assert.True(t, tF == clonedTF)
}

func TestTalentFileFuncToMap(t *testing.T) {
	// Success
	tF := talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"talent_id":      "talentId1",
		"class_id":       "classId",
		"skill_id":       "skillId",
		"required_level": 1,
		"required_stats": "requiredStats",
		"parent":         "parent",
		"name":           "name",
		"image_url":      "imageURL",
		"url":            "uRL",
	}, tF.ToMap())
}

func TestTalentFileFuncNewTalentFile(t *testing.T) {
	// Success
	nTF := NewTalentFile("talentId1", "classId", "skillId", 1, "requiredStats", "parent", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		talentFile{talentId: "talentId1", classId: "classId", skillId: "skillId", requiredLevel: 1, requiredStats: "requiredStats", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nTF,
	)
}
