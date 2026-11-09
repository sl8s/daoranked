package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSkillFileFuncId(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", sF.Id())
}

func TestSkillFileFuncParent(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "parent", sF.Parent())
}

func TestSkillFileFuncName(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", sF.Name())
}

func TestSkillFileFuncImageURL(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", sF.ImageURL())
}

func TestSkillFileFuncURL(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", sF.URL())
}

func TestSkillFileFuncClone(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedSF := sF.Clone()
	assert.True(t, sF == clonedSF)
}

func TestSkillFileFuncToMap(t *testing.T) {
	// Success
	sF := skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"parent":    "parent",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, sF.ToMap())
}

func TestSkillFileFuncNewSkillFile(t *testing.T) {
	// Success
	nSF := NewSkillFile("id1", "parent", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		skillFile{id: "id1", parent: "parent", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nSF,
	)
}
