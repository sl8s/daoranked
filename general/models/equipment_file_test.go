package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEquipmentFileFuncId(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "id1", eF.Id())
}

func TestEquipmentFileFuncName(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "name", eF.Name())
}

func TestEquipmentFileFuncImageURL(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "imageURL", eF.ImageURL())
}

func TestEquipmentFileFuncURL(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, "uRL", eF.URL())
}

func TestEquipmentFileFuncClone(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	clonedEF := eF.Clone()
	assert.True(t, eF == clonedEF)
}

func TestEquipmentFileFuncToMap(t *testing.T) {
	// Success
	eF := equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"}
	assert.Equal(t, map[string]any{
		"id":        "id1",
		"name":      "name",
		"image_url": "imageURL",
		"url":       "uRL",
	}, eF.ToMap())
}

func TestEquipmentFileFuncNewEquipmentFile(t *testing.T) {
	// Success
	nEF := NewEquipmentFile("id1", "name", "imageURL", "uRL")
	assert.Equal(
		t,
		equipmentFile{id: "id1", name: "name", imageURL: "imageURL", uRL: "uRL"},
		nEF,
	)
}
