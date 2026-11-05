package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestExceptionalTalentFileFuncId(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", eTF.Id())
}

func TestExceptionalTalentFileFuncName(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", eTF.Name())
}

func TestExceptionalTalentFileFuncImageURL(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", eTF.ImageURL())
}

func TestExceptionalTalentFileFuncURL(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", eTF.URL())
}

func TestExceptionalTalentFileFuncClone(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedETF := eTF.Clone()
	assert.True(t, eTF == clonedETF)
}

func TestExceptionalTalentFileFuncToMap(t *testing.T) {
	// Success
	eTF := exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, eTF.ToMap())
}

func TestExceptionalTalentFileFuncNewExceptionalTalentFile(t *testing.T) {
	// Success
	nETF := NewExceptionalTalentFile("id1", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		exceptionalTalentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nETF,
	)
}
