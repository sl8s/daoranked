package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTalentFileFuncId(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", tF.Id())
}

func TestTalentFileFuncClassId(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId", tF.ClassId())
}

func TestTalentFileFuncParent(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "parent", tF.Parent())
}

func TestTalentFileFuncName(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", tF.Name())
}

func TestTalentFileFuncImageURL(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", tF.ImageURL())
}

func TestTalentFileFuncURL(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", tF.URL())
}

func TestTalentFileFuncClone(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedTF := tF.Clone()
	assert.True(t, tF == clonedTF)
}

func TestTalentFileFuncToMap(t *testing.T) {
	// Success
	tF := talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"class_id":  "classId",
		"parent":    "parent",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, tF.ToMap())
}

func TestTalentFileFuncNewTalentFile(t *testing.T) {
	// Success
	nTF := NewTalentFile("id1", "classId", "parent", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		talentFile{id: "id1", classId: "classId", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nTF,
	)
}
