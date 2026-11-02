package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSpecializationFileFuncId(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", sF.Id())
}

func TestSpecializationFileFuncClassId(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "classId", sF.ClassId())
}

func TestSpecializationFileFuncName(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", sF.Name())
}

func TestSpecializationFileFuncImageURL(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", sF.ImageURL())
}

func TestSpecializationFileFuncURL(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", sF.URL())
}

func TestSpecializationFileFuncClone(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedSF := sF.Clone()
	assert.True(t, sF == clonedSF)
}

func TestSpecializationFileFuncToMap(t *testing.T) {
	// Success
	sF := specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"class_id":  "classId",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, sF.ToMap())
}

func TestSpecializationFileFuncNewSpecializationFile(t *testing.T) {
	// Success
	nSF := NewSpecializationFile("id1", "classId", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		specializationFile{id: "id1", classId: "classId", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nSF,
	)
}
